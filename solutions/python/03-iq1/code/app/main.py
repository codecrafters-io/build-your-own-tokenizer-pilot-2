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


def main():
    command = sys.argv[1]
    options, args = parse_args(sys.argv[2:])

    if command == "encode":
        text = args[0]
        print(" ".join(str(b) for b in text.encode("utf-8")))
    elif command == "decode":
        if "--ranks" in options:
            tokens = {rank: token for token, rank in load_ranks(options["--ranks"]).items()}
            data = b"".join(tokens[int(arg)] for arg in args)
        else:
            data = bytes(int(arg) for arg in args)
        print(data.decode("utf-8", errors="replace"))
    else:
        print(f"Unknown command: {command}", file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()
