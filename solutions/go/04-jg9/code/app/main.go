package main

import (
	"encoding/base64"
	"flag"
	"fmt"
	"os"
	"slices"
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

	ranks := defaultRanks()
	if *ranksPath != "" {
		var err error
		if ranks, err = loadRanks(*ranksPath); err != nil {
			return err
		}
	}

	switch command {
	case "encode":
		tokens, err := bytePairMerge(args[0], ranks)
		if err != nil {
			return err
		}
		ids := make([]string, len(tokens))
		for i, token := range tokens {
			ids[i] = strconv.Itoa(token)
		}
		fmt.Println(strings.Join(ids, " "))
	case "decode":
		tokens := make(map[int]string, len(ranks))
		for token, rank := range ranks {
			tokens[rank] = token
		}
		var data []byte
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

// defaultRanks is what there is with no ranks file: each byte is its own token, and its rank is its value.
func defaultRanks() map[string]int {
	ranks := make(map[string]int, 256)
	for b := range 256 {
		ranks[string([]byte{byte(b)})] = b
	}
	return ranks
}

// bytePairMerge splits piece into its bytes, then merges the adjacent pair whose joined bytes have the lowest rank,
// the leftmost on a tie, until none can be. It returns the ranks of the parts that are left.
func bytePairMerge(piece string, ranks map[string]int) ([]int, error) {
	parts := make([]string, len(piece))
	for i := range len(piece) {
		parts[i] = piece[i : i+1]
	}
	for len(parts) > 1 {
		best, bestRank := -1, 0
		for i := range len(parts) - 1 {
			rank, ok := ranks[parts[i]+parts[i+1]]
			if ok && (best == -1 || rank < bestRank) {
				best, bestRank = i, rank
			}
		}
		if best == -1 {
			break
		}
		parts[best] += parts[best+1]
		parts = slices.Delete(parts, best+1, best+2)
	}

	tokens := make([]int, len(parts))
	for i, part := range parts {
		rank, ok := ranks[part]
		if !ok {
			return nil, fmt.Errorf("the ranks file has no rank for %q", part)
		}
		tokens[i] = rank
	}
	return tokens, nil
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
