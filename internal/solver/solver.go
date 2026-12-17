// Package solver trouve les instructions qui trient la pile a.
package solver

import (
	"sort"

	"push-swap/internal/stack"
)

// au-delà de 7 éléments, le BFS devient trop lent
const maxOptimal = 7

// Solve renvoie les instructions qui trient values.
func Solve(values []int) []stack.Op {
	s := stack.New(ranks(values))
	if s.Sorted() {
		return nil
	}
	if len(values) <= maxOptimal {
		return solveOptimal(s)
	}
	return solveGreedy(s)
}

// ranks remplace chaque valeur par son rang : [40 -5 12] devient [2 0 1].
func ranks(values []int) []int {
	sorted := append([]int(nil), values...)
	sort.Ints(sorted)

	result := make([]int, len(values))
	for i, v := range values {
		result[i] = sort.SearchInts(sorted, v)
	}
	return result
}
