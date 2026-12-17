package solver

import (
	"math/rand"
	"testing"

	"push-swap/internal/stack"
)

// checkSolve vérifie que Solve trie values et renvoie le nombre d'instructions.
func checkSolve(t *testing.T, values []int) int {
	t.Helper()
	ops := Solve(values)
	s := stack.New(values)
	for _, op := range ops {
		s.Exec(op)
	}
	if !s.Sorted() {
		t.Fatalf("%v n'est pas triée par %v", values, ops)
	}
	return len(ops)
}

func TestSolveKnownLengths(t *testing.T) {
	tests := []struct {
		values []int
		max    int
	}{
		{nil, 0},
		{[]int{42}, 0},
		{[]int{1, 2, 3}, 0},
		{[]int{2, 1}, 1},
		{[]int{2, 3, 1}, 1},
		{[]int{3, 2, 1}, 2},
		{[]int{2, 1, 3, 6, 5, 8}, 7}, // exemple du sujet
		{[]int{4, 67, 3, 87, 23}, 6}, // exemple du sujet
		{[]int{48213, 48209, 48215, 48210, 48212, 48211}, 12},
	}
	for _, tt := range tests {
		if got := checkSolve(t, tt.values); got > tt.max {
			t.Errorf("%v : %d instructions, maximum attendu %d", tt.values, got, tt.max)
		}
	}
}

// Teste toutes les permutations de 1 à 5 éléments.
func TestSolveAllSmallPermutations(t *testing.T) {
	var permute func(values []int, k int)
	permute = func(values []int, k int) {
		if k == len(values) {
			checkSolve(t, values)
			return
		}
		for i := k; i < len(values); i++ {
			values[k], values[i] = values[i], values[k]
			permute(values, k+1)
			values[k], values[i] = values[i], values[k]
		}
	}
	for n := 1; n <= 5; n++ {
		values := make([]int, n)
		for i := range values {
			values[i] = i
		}
		permute(values, 0)
	}
}

func TestSolveRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	tests := []struct{ size, max int }{
		{8, 40},
		{20, 100},
		{100, 700},
		{500, 5500},
	}
	for _, tt := range tests {
		for i := 0; i < 20; i++ {
			values := rng.Perm(tt.size)
			for j := range values {
				values[j] = values[j]*3 - tt.size // valeurs négatives et non consécutives
			}
			if got := checkSolve(t, values); got > tt.max {
				t.Errorf("taille %d : %d instructions, maximum %d", tt.size, got, tt.max)
			}
		}
	}
}

// Cas particuliers pour la méthode gloutonne : triée, inversée, décalée.
func TestSolveLargeSpecialCases(t *testing.T) {
	const n = 50
	sorted, reversed, shifted := make([]int, n), make([]int, n), make([]int, n)
	for i := 0; i < n; i++ {
		sorted[i] = i
		reversed[i] = n - i
		shifted[i] = (i + 3) % n
	}
	if got := checkSolve(t, sorted); got != 0 {
		t.Errorf("pile triée : %d instructions, attendu 0", got)
	}
	checkSolve(t, reversed)
	if got := checkSolve(t, shifted); got != 3 {
		t.Errorf("pile décalée de 3 : %d instructions, attendu 3", got)
	}
}
