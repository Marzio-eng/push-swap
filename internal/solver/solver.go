// Package solver calcule une liste d'instructions push-swap qui trie la pile a.
//
// Deux méthodes sont utilisées selon la taille de la pile :
//   - petite pile : recherche exhaustive, le résultat est le plus court possible
//     (voir optimal.go) ;
//   - grande pile : méthode gloutonne qui donne un résultat court, sans garantie
//     que ce soit le minimum (voir greedy.go).
package solver

import (
	"sort"

	"push-swap/internal/stack"
)

// maxOptimal est la taille maximale traitée par la recherche exhaustive.
// Au-delà, le nombre d'états, (n+1)!, devient trop grand.
const maxOptimal = 7

// Solve renvoie les instructions qui trient values. Les valeurs doivent être
// toutes différentes.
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

// ranks remplace chaque valeur par son rang (0 pour la plus petite).
// Seul l'ordre compte, et des rangs consécutifs simplifient les algorithmes.
// Exemple : [40 -5 12] devient [2 0 1].
func ranks(values []int) []int {
	sorted := append([]int(nil), values...)
	sort.Ints(sorted)

	result := make([]int, len(values))
	for i, v := range values {
		result[i] = sort.SearchInts(sorted, v)
	}
	return result
}
