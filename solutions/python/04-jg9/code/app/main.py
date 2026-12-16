import base64
import sys

FLAGS = ("--ranks",)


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


def main():
    command = sys.argv[1]
    options, args = parse_args(sys.argv[2:])
    ranks = load_ranks(options["--ranks"]) if "--ranks" in options else default_ranks()

    if command == "encode":
        text = args[0]
        print(" ".join(map(str, byte_pair_merge(text.encode("utf-8"), ranks))))
    elif command == "decode":
        tokens = {rank: token for token, rank in ranks.items()}
        data = b"".join(tokens[int(arg)] for arg in args)
        print(data.decode("utf-8", errors="replace"))
    else:
        print(f"Unknown command: {command}", file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()
