import base64
import sys

import regex

# GPT-2's pattern, the pat_str of tiktoken's r50k_base.
GPT2_PATTERN = r"""'(?:[sdmt]|ll|ve|re)| ?\p{L}++| ?\p{N}++| ?[^\s\p{L}\p{N}]++|\s++$|\s+(?!\S)|\s"""

# GPT-4's pattern, the pat_str of tiktoken's cl100k_base.
CL100K_PATTERN = (
    r"""'(?i:[sdmt]|ll|ve|re)|[^\r\n\p{L}\p{N}]?+\p{L}++|\p{N}{1,3}+| ?[^\s\p{L}\p{N}]++[\r\n]*+|\s++$|\s*[\r\n]|\s+(?!\S)|\s"""
)

PATTERNS = {None: GPT2_PATTERN, "cl100k_base": CL100K_PATTERN}

# Special tokens aren't in the ranks file, so each encoding lists its own.
SPECIAL_TOKENS = {
    None: {},
    "cl100k_base": {
        "<|endoftext|>": 100257,
        "<|fim_prefix|>": 100258,
        "<|fim_middle|>": 100259,
        "<|fim_suffix|>": 100260,
        "<|endofprompt|>": 100276,
    },
}

FLAGS = ("--ranks", "--encoding", "--allowed-special")


def parse_args(args):
    options, rest = {}, []
    i = 0
    while i < len(args):
        if args[i] in FLAGS:
            options[args[i]] = args[i + 1]
            i += 2
        else:
            rest.append(args[i])
            i += 1
    return options, rest


def load_ranks(path):
    """Reads a .tiktoken file: each line is a token's bytes in base64, a space and its rank."""
    ranks = {}
    with open(path, "rb") as f:
        for line in f:
            if line.strip():
                token, rank = line.split()
                ranks[base64.b64decode(token)] = int(rank)
    return ranks


def default_ranks():
    """With no ranks file, each byte is its own token, and its id is its value."""
    return {bytes([b]): b for b in range(256)}


def byte_pair_merge(piece, ranks):
    """Merges the adjacent pair whose joined bytes have the lowest rank, the leftmost on a tie, until none can."""
    parts = [piece[i : i + 1] for i in range(len(piece))]
    while len(parts) > 1:
        best = None
        for i in range(len(parts) - 1):
            rank = ranks.get(parts[i] + parts[i + 1])
            if rank is not None and (best is None or rank < best[0]):
                best = (rank, i)
        if best is None:
            break
        i = best[1]
        parts[i : i + 2] = [parts[i] + parts[i + 1]]
    return [ranks[part] for part in parts]


def encode(text, ranks, pattern):
    """Splits the text into pieces, then merges each piece on its own."""
    tokens = []
    for piece in regex.findall(pattern, text):
        tokens.extend(byte_pair_merge(piece.encode("utf-8"), ranks))
    return tokens


def encode_with_special_tokens(text, ranks, pattern, special_tokens, allowed_special):
    """Refuses text with a special token in it, unless they're allowed, then each one becomes its id."""
    if not allowed_special:
        for special in special_tokens:
            if special in text:
                raise ValueError(f"Encountered text corresponding to disallowed special token {special!r}")
        return encode(text, ranks, pattern)

    tokens = []
    start = 0
    if special_tokens:
        special_pattern = "|".join(regex.escape(special) for special in special_tokens)
        for match in regex.finditer(special_pattern, text):
            tokens.extend(encode(text[start : match.start()], ranks, pattern))
            tokens.append(special_tokens[match.group()])
            start = match.end()
    tokens.extend(encode(text[start:], ranks, pattern))
    return tokens


def main():
    command = sys.argv[1]
    options, args = parse_args(sys.argv[2:])
    ranks = load_ranks(options["--ranks"]) if "--ranks" in options else default_ranks()
    pattern = PATTERNS[options.get("--encoding")]
    special_tokens = SPECIAL_TOKENS[options.get("--encoding")]

    if command == "encode":
        text = args[0]
        allowed_special = options.get("--allowed-special") == "all"
        try:
            tokens = encode_with_special_tokens(text, ranks, pattern, special_tokens, allowed_special)
        except ValueError as e:
            print(e, file=sys.stderr)
            sys.exit(1)
        print(" ".join(map(str, tokens)))
    elif command == "decode":
        tokens = {rank: token for token, rank in ranks.items()}
        tokens.update({rank: special.encode("utf-8") for special, rank in special_tokens.items()})
        data = b"".join(tokens[int(arg)] for arg in args)
        print(data.decode("utf-8", errors="replace"))
    else:
        print(f"Unknown command: {command}", file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()
