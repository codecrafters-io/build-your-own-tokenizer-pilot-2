package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

func main() {
	command, args := os.Args[1], os.Args[2:]

	switch command {
	case "encode":
		text := args[0]
		tokens := make([]string, len(text))
		for i := 0; i < len(text); i++ {
			tokens[i] = strconv.Itoa(int(text[i]))
		}
		fmt.Println(strings.Join(tokens, " "))
	case "decode":
		data := make([]byte, len(args))
		for i, arg := range args {
			b, err := strconv.ParseUint(arg, 10, 8)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			data[i] = byte(b)
		}
		fmt.Println(decodeUTF8(data))
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		os.Exit(1)
	}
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
