package main

import (
	"encoding/base64"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

func main() {
	if err := run(os.Args[1], os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(command string, args []string) error {
	flags := flag.NewFlagSet(command, flag.ExitOnError)
	ranksPath := flags.String("ranks", "", "a .tiktoken file with each token's rank")
	flags.Parse(args) // On a bad flag, it prints the usage and exits.
	args = flags.Args()

	switch command {
	case "encode":
		text := args[0]
		tokens := make([]string, len(text))
		for i := 0; i < len(text); i++ {
			tokens[i] = strconv.Itoa(int(text[i]))
		}
		fmt.Println(strings.Join(tokens, " "))
	case "decode":
		var data []byte
		if *ranksPath != "" {
			ranks, err := loadRanks(*ranksPath)
			if err != nil {
				return err
			}
			tokens := make(map[int]string, len(ranks))
			for token, rank := range ranks {
				tokens[rank] = token
			}
			for _, arg := range args {
				rank, err := strconv.Atoi(arg)
				if err != nil {
					return err
				}
				token, ok := tokens[rank]
				if !ok {
					return fmt.Errorf("no token has rank %d", rank)
				}
				data = append(data, token...)
			}
		} else {
			for _, arg := range args {
				b, err := strconv.ParseUint(arg, 10, 8)
				if err != nil {
					return err
				}
				data = append(data, byte(b))
			}
		}
		fmt.Println(decodeUTF8(data))
	default:
		return fmt.Errorf("unknown command: %s", command)
	}
	return nil
}

// loadRanks reads a .tiktoken file: each line is a token's bytes in base64, a space and its rank. A token's bytes
// are kept in a string, so they can be a map's key.
func loadRanks(path string) (map[string]int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	ranks := map[string]int{}
	for line := range strings.Lines(string(data)) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 2 {
			return nil, fmt.Errorf("%s: expected a token and a rank, got %q", path, line)
		}
		token, err := base64.StdEncoding.DecodeString(fields[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		rank, err := strconv.Atoi(fields[1])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		ranks[string(token)] = rank
	}
	return ranks, nil
}

// decodeUTF8 decodes data as Python's decode("utf-8", errors="replace") does: each invalid byte becomes U+FFFD,
// except that the bytes of a character cut off partway become one U+FFFD together.
func decodeUTF8(data []byte) string {
	var text strings.Builder
	for len(data) > 0 {
		r, size := utf8.DecodeRune(data)
		if r == utf8.RuneError && size == 1 {
			// FullRune is false only while the bytes are the start of a character that hasn't ended.
			for size < len(data) && !utf8.FullRune(data[:size+1]) {
				size++
			}
		}
		text.WriteRune(r)
		data = data[size:]
	}
	return text.String()
}
