import sys


def main():
    command, args = sys.argv[1], sys.argv[2:]

    if command == "encode":
        text = args[0]
        print(" ".join(str(b) for b in text.encode("utf-8")))
    elif command == "decode":
        data = bytes(int(arg) for arg in args)
        print(data.decode("utf-8", errors="replace"))
    else:
        print(f"Unknown command: {command}", file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()
