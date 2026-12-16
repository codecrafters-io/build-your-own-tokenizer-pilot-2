package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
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
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		os.Exit(1)
	}
}
