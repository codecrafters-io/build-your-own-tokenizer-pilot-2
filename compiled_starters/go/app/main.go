package main

import (
	"fmt"
	"os"
	// TODO: Uncomment the code below to pass the first stage
	// "strconv"
	// "strings"
)

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")

	// TODO: Uncomment the code below to pass the first stage
	// command, args := os.Args[1], os.Args[2:]
	//
	// switch command {
	// case "encode":
	// 	text := args[0]
	// 	tokens := make([]string, len(text))
	// 	for i := 0; i < len(text); i++ {
	// 		tokens[i] = strconv.Itoa(int(text[i]))
	// 	}
	// 	fmt.Println(strings.Join(tokens, " "))
	// default:
	// 	fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
	// 	os.Exit(1)
	// }
}
