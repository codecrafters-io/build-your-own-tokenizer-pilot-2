package main

import (
	"encoding/base64"
	"flag"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/dlclark/regexp2"
)

// GPT-2's pattern, the pat_str of tiktoken's r50k_base. regexp2 has no possessive quantifiers, so it's written with
// \p{L}+ for \p{L}++ and so on. It splits text into the same pieces, as backtracking into those runs never finds
// another match.
var gpt2Pattern = regexp2.MustCompile(`'(?:[sdmt]|ll|ve|re)| ?\p{L}+| ?\p{N}+| ?[^\s\p{L}\p{N}]+|\s+$|\s+(?!\S)|\s`, regexp2.None)

// GPT-4's pattern, the pat_str of tiktoken's cl100k_base, also written without possessive quantifiers.
var cl100kPattern = regexp2.MustCompile(`'(?i:[sdmt]|ll|ve|re)|[^\r\n\p{L}\p{N}]?\p{L}+|\p{N}{1,3}| ?[^\s\p{L}\p{N}]+[\r\n]*|\s+$|\s*[\r\n]|\s+(?!\S)|\s`, regexp2.None)

// patterns has each encoding's pattern. Without --encoding, it's GPT-2's.
var patterns = map[string]*regexp2.Regexp{"": gpt2Pattern, "cl100k_base": cl100kPattern}

// Special tokens aren't in the ranks file, so each encoding lists its own.
var specialTokens = map[string]map[string]int{
	"": {},
	"cl100k_base": {
		"<|endoftext|>":   100257,
		"<|fim_prefix|>":  100258,
		"<|fim_middle|>":  100259,
		"<|fim_suffix|>":  100260,
		"<|endofprompt|>": 100276,
	},
}

func main() {
	if err := run(os.Args[1], os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(command string, args []string) error {
	flags := flag.NewFlagSet(command, flag.ExitOnError)
	ranksPath := flags.String("ranks", "", "a .tiktoken file with each token's rank")
	encoding := flags.String("encoding", "", "the encoding whose pattern splits the text, such as cl100k_base")
	allowedSpecial := flags.String("allowed-special", "", `"all" to encode each special token as its rank`)
	flags.Parse(args) // On a bad flag, it prints the usage and exits.
	args = flags.Args()

	ranks := defaultRanks()
	if *ranksPath != "" {
		var err error
		if ranks, err = loadRanks(*ranksPath); err != nil {
			return err
		}
	}
	pattern, ok := patterns[*encoding]
	if !ok {
		return fmt.Errorf("unknown encoding: %s", *encoding)
	}
	specials := specialTokens[*encoding]

	switch command {
	case "encode":
		tokens, err := encodeWithSpecialTokens(args[0], ranks, pattern, specials, *allowedSpecial == "all")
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
		for special, rank := range specials {
			tokens[rank] = special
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

// findAll returns the pieces of text that pattern matches, one after another.
func findAll(pattern *regexp2.Regexp, text string) ([]string, error) {
	var pieces []string
	match, err := pattern.FindStringMatch(text)
	for match != nil {
		pieces = append(pieces, match.String())
		match, err = pattern.FindNextMatch(match)
	}
	return pieces, err
}

// encode splits text into pieces, then merges each piece on its own.
func encode(text string, ranks map[string]int, pattern *regexp2.Regexp) ([]int, error) {
	pieces, err := findAll(pattern, text)
	if err != nil {
		return nil, err
	}
	var tokens []int
	for _, piece := range pieces {
		pieceTokens, err := bytePairMerge(piece, ranks)
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, pieceTokens...)
	}
	return tokens, nil
}

// encodeWithSpecialTokens refuses text with a special token in it unless they're allowed, and then each one becomes
// its rank.
func encodeWithSpecialTokens(text string, ranks map[string]int, pattern *regexp2.Regexp, specials map[string]int, allowSpecial bool) ([]int, error) {
	if len(specials) == 0 {
		return encode(text, ranks, pattern)
	}
	var quoted []string
	for _, special := range slices.Sorted(maps.Keys(specials)) {
		quoted = append(quoted, regexp.QuoteMeta(special))
	}
	specialPattern := regexp.MustCompile(strings.Join(quoted, "|"))

	if !allowSpecial {
		if special := specialPattern.FindString(text); special != "" {
			return nil, fmt.Errorf("encountered text corresponding to disallowed special token %q", special)
		}
		return encode(text, ranks, pattern)
	}

	var tokens []int
	start := 0
	for _, match := range specialPattern.FindAllStringIndex(text, -1) {
		before, err := encode(text[start:match[0]], ranks, pattern)
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, before...)
		tokens = append(tokens, specials[text[match[0]:match[1]]])
		start = match[1]
	}
	rest, err := encode(text[start:], ranks, pattern)
	if err != nil {
		return nil, err
	}
	return append(tokens, rest...), nil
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
