package stack

import (
	"reflect"
	"testing"
)

func TestExec(t *testing.T) {
	tests := []struct {
		op           Op
		a, b         []int
		wantA, wantB []int
	}{
		{PA, []int{1, 2}, []int{3, 4}, []int{3, 1, 2}, []int{4}},
		{PB, []int{1, 2}, []int{3, 4}, []int{2}, []int{1, 3, 4}},
		{SA, []int{1, 2, 3}, []int{4, 5, 6}, []int{2, 1, 3}, []int{4, 5, 6}},
		{SB, []int{1, 2, 3}, []int{4, 5, 6}, []int{1, 2, 3}, []int{5, 4, 6}},
		{SS, []int{1, 2, 3}, []int{4, 5, 6}, []int{2, 1, 3}, []int{5, 4, 6}},
		{RA, []int{1, 2, 3}, []int{4, 5, 6}, []int{2, 3, 1}, []int{4, 5, 6}},
		{RB, []int{1, 2, 3}, []int{4, 5, 6}, []int{1, 2, 3}, []int{5, 6, 4}},
		{RR, []int{1, 2, 3}, []int{4, 5, 6}, []int{2, 3, 1}, []int{5, 6, 4}},
		{RRA, []int{1, 2, 3}, []int{4, 5, 6}, []int{3, 1, 2}, []int{4, 5, 6}},
		{RRB, []int{1, 2, 3}, []int{4, 5, 6}, []int{1, 2, 3}, []int{6, 4, 5}},
		{RRR, []int{1, 2, 3}, []int{4, 5, 6}, []int{3, 1, 2}, []int{6, 4, 5}},
	}
	for _, tt := range tests {
		t.Run(string(tt.op), func(t *testing.T) {
			s := &Stacks{A: tt.a, B: tt.b}
			s.Exec(tt.op)
			if !reflect.DeepEqual(s.A, tt.wantA) || !reflect.DeepEqual(s.B, tt.wantB) {
				t.Errorf("a=%v b=%v, attendu a=%v b=%v", s.A, s.B, tt.wantA, tt.wantB)
			}
		})
	}
}

// Aucune instruction ne doit paniquer sur des piles vides ou d'un élément.
func TestExecSmallStacks(t *testing.T) {
	for _, values := range [][]int{nil, {1}} {
		for _, op := range Ops {
			s := New(values)
			s.Exec(op)
			if got := len(s.A) + len(s.B); got != len(values) {
				t.Errorf("%s sur %v : %d éléments après exécution", op, values, got)
			}
		}
	}
}

// Déroule l'exemple complet du sujet.
func TestSubjectExample(t *testing.T) {
	s := New([]int{2, 1, 3, 6, 5, 8})
	for _, op := range []Op{SA, PB, PB, PB, RA, RB, RRA, RRB, SA, PA, PA, PA} {
		s.Exec(op)
	}
	if !s.Sorted() {
		t.Errorf("pile non triée : a=%v b=%v", s.A, s.B)
	}
}

func TestSorted(t *testing.T) {
	tests := []struct {
		name string
		s    Stacks
		want bool
	}{
		{"vide", Stacks{}, true},
		{"triée", Stacks{A: []int{-1, 0, 5}}, true},
		{"non triée", Stacks{A: []int{0, -1, 5}}, false},
		{"b non vide", Stacks{A: []int{1, 2}, B: []int{3}}, false},
	}
	for _, tt := range tests {
		if got := tt.s.Sorted(); got != tt.want {
			t.Errorf("%s : Sorted() = %v, attendu %v", tt.name, got, tt.want)
		}
	}
}

func TestNewCopiesValues(t *testing.T) {
	values := []int{2, 1}
	New(values).Exec(SA)
	if values[0] != 2 {
		t.Error("New ne doit pas partager le slice de l'appelant")
	}
}
