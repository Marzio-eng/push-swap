// Package stack implémente les piles a et b ainsi que les 11 instructions
// du langage push-swap.
package stack

import "sort"

// Op est une instruction du langage push-swap.
type Op string

// Les 11 instructions disponibles.
const (
	PA  Op = "pa"  // déplace le sommet de b vers a
	PB  Op = "pb"  // déplace le sommet de a vers b
	SA  Op = "sa"  // échange les 2 premiers éléments de a
	SB  Op = "sb"  // échange les 2 premiers éléments de b
	SS  Op = "ss"  // sa et sb
	RA  Op = "ra"  // le premier élément de a devient le dernier
	RB  Op = "rb"  // le premier élément de b devient le dernier
	RR  Op = "rr"  // ra et rb
	RRA Op = "rra" // le dernier élément de a devient le premier
	RRB Op = "rrb" // le dernier élément de b devient le premier
	RRR Op = "rrr" // rra et rrb
)

// Ops liste toutes les instructions valides.
var Ops = []Op{PA, PB, SA, SB, SS, RA, RB, RR, RRA, RRB, RRR}

// Valid indique si op est l'une des 11 instructions.
func (op Op) Valid() bool {
	for _, valid := range Ops {
		if op == valid {
			return true
		}
	}
	return false
}

// Stacks contient les deux piles. L'indice 0 est le sommet de chaque pile.
type Stacks struct {
	A, B []int
}

// New crée les deux piles : a reçoit une copie de values, b est vide.
func New(values []int) *Stacks {
	return &Stacks{A: append([]int(nil), values...)}
}

// Clone renvoie une copie indépendante des deux piles.
func (s *Stacks) Clone() *Stacks {
	return &Stacks{
		A: append([]int(nil), s.A...),
		B: append([]int(nil), s.B...),
	}
}

// Exec exécute une instruction. Une instruction impossible (par exemple pa
// quand b est vide) ne fait rien.
func (s *Stacks) Exec(op Op) {
	switch op {
	case PA:
		push(&s.B, &s.A)
	case PB:
		push(&s.A, &s.B)
	case SA:
		swap(s.A)
	case SB:
		swap(s.B)
	case SS:
		swap(s.A)
		swap(s.B)
	case RA:
		rotate(s.A)
	case RB:
		rotate(s.B)
	case RR:
		rotate(s.A)
		rotate(s.B)
	case RRA:
		reverseRotate(s.A)
	case RRB:
		reverseRotate(s.B)
	case RRR:
		reverseRotate(s.A)
		reverseRotate(s.B)
	}
}

// Sorted indique si a est triée dans l'ordre croissant et b est vide.
func (s *Stacks) Sorted() bool {
	return len(s.B) == 0 && sort.IntsAreSorted(s.A)
}

// push déplace le sommet de src vers le sommet de dst.
func push(src, dst *[]int) {
	if len(*src) == 0 {
		return
	}
	top := (*src)[0]
	*src = (*src)[1:]

	*dst = append(*dst, 0)
	copy((*dst)[1:], *dst)
	(*dst)[0] = top
}

func swap(s []int) {
	if len(s) > 1 {
		s[0], s[1] = s[1], s[0]
	}
}

func rotate(s []int) {
	if len(s) > 1 {
		first := s[0]
		copy(s, s[1:])
		s[len(s)-1] = first
	}
}

func reverseRotate(s []int) {
	if len(s) > 1 {
		last := s[len(s)-1]
		copy(s[1:], s)
		s[0] = last
	}
}
