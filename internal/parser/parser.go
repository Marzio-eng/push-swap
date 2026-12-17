// Package parser lit et vérifie les entiers et les instructions.
package parser

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"push-swap/internal/stack"
)

// Integers convertit les arguments en entiers.
// Renvoie une erreur si ce n'est pas un entier ou s'il y a un doublon.
func Integers(args []string) ([]int, error) {
	fields := strings.Fields(strings.Join(args, " "))
	values := make([]int, 0, len(fields))
	seen := make(map[int]bool, len(fields))

	for _, field := range fields {
		n, err := strconv.Atoi(field)
		if err != nil {
			return nil, fmt.Errorf("entier invalide %q: %w", field, err)
		}
		if seen[n] {
			return nil, fmt.Errorf("doublon: %d", n)
		}
		seen[n] = true
		values = append(values, n)
	}
	return values, nil
}

// Instructions lit une instruction par ligne.
// Les lignes vides sont acceptées seulement à la fin (echo -e en ajoute une).
func Instructions(r io.Reader) ([]stack.Op, error) {
	var ops []stack.Op
	blank := false

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			blank = true
			continue
		}
		op := stack.Op(line)
		if blank || !op.Valid() {
			return nil, fmt.Errorf("instruction invalide près de %q", line)
		}
		ops = append(ops, op)
	}
	return ops, scanner.Err()
}
