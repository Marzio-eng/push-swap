// Le programme checker rejoue une liste d'instructions et vérifie qu'elle trie
// la pile a.
package main

import (
	"fmt"
	"io"
	"os"

	"push-swap/internal/parser"
	"push-swap/internal/stack"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run est séparée de main pour pouvoir être testée.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	values, err := parser.Integers(args)
	if err != nil {
		fmt.Fprintln(stderr, "Error")
		return 1
	}
	if len(values) == 0 {
		return 0
	}

	ops, err := parser.Instructions(stdin)
	if err != nil {
		fmt.Fprintln(stderr, "Error")
		return 1
	}

	s := stack.New(values)
	for _, op := range ops {
		s.Exec(op)
	}
	if s.Sorted() {
		fmt.Fprintln(stdout, "OK")
	} else {
		fmt.Fprintln(stdout, "KO")
	}
	return 0
}
