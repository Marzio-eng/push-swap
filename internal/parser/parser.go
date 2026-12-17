// Package parser lit et valide les entrées des deux programmes : la liste
// d'entiers et la liste d'instructions.
package parser

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"push-swap/internal/stack"
)

// Integers convertit les arguments en entiers. Les nombres peuvent être dans un
// seul argument ("2 1 3") ou dans plusieurs (2 1 3). Une erreur est renvoyée si
// une valeur n'est pas un entier ou si elle apparaît deux fois.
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

// Instructions lit une instruction par ligne jusqu'à la fin de r.
//
// Les lignes vides sont tolérées uniquement à la fin de l'entrée, car
// `echo -e "sa\npb\n"` (utilisé dans le sujet) en produit une. Toute autre
// ligne qui n'est pas exactement une instruction est une erreur.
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
