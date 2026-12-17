// Le programme push-swap affiche les instructions qui trient la pile a.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"push-swap/internal/parser"
	"push-swap/internal/solver"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run est séparée de main pour pouvoir être testée.
func run(args []string, stdout, stderr io.Writer) int {
	values, err := parser.Integers(args)
	if err != nil {
		fmt.Fprintln(stderr, "Error")
		return 1
	}

	out := bufio.NewWriter(stdout)
	for _, op := range solver.Solve(values) {
		fmt.Fprintln(out, op)
	}
	if err := out.Flush(); err != nil {
		return 1
	}
	return 0
}
