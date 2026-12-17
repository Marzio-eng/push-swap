package solver

import (
	"sort"

	"push-swap/internal/stack"
)

// program exécute les instructions sur les piles tout en les enregistrant.
type program struct {
	*stack.Stacks
	ops []stack.Op
}

// do exécute et enregistre n fois l'instruction op.
func (p *program) do(op stack.Op, n int) {
	for i := 0; i < n; i++ {
		p.Exec(op)
		p.ops = append(p.ops, op)
	}
}

// rotate fait tourner a de ra positions et b de rb positions. Un nombre
// positif utilise ra/rb, un nombre négatif rra/rrb. Les rotations de même sens
// sont regroupées en rr ou rrr.
func (p *program) rotate(ra, rb int) {
	if ra > 0 && rb > 0 {
		both := min(ra, rb)
		p.do(stack.RR, both)
		ra, rb = ra-both, rb-both
	}
	if ra < 0 && rb < 0 {
		both := min(-ra, -rb)
		p.do(stack.RRR, both)
		ra, rb = ra+both, rb+both
	}
	p.do(stack.RA, ra)
	p.do(stack.RRA, -ra)
	p.do(stack.RB, rb)
	p.do(stack.RRB, -rb)
}

// solveGreedy trie en trois étapes :
//  1. garder dans a les éléments déjà dans le bon ordre, envoyer le reste dans b ;
//  2. ramener les éléments de b un par un, toujours le moins coûteux d'abord ;
//  3. tourner a pour placer le plus petit élément au sommet.
func solveGreedy(s *stack.Stacks) []stack.Op {
	p := &program{Stacks: s}
	p.emptyIntoB()
	for len(p.B) > 0 {
		p.insertCheapest()
	}
	p.rotate(shortest(indexOf(p.A, 0), len(p.A)), 0)
	return p.ops
}

// emptyIntoB envoie dans b tout ce qui ne fait pas partie de la plus longue
// suite croissante de a. Les petites valeurs sont placées au fond de b et les
// grandes au sommet, ce qui raccourcit les rotations de l'étape suivante.
func (p *program) emptyIntoB() {
	size := len(p.A)
	keep := longestIncreasing(p.A)
	toPush := size - len(keep)

	// Les rotations sont mises en attente jusqu'au prochain pb, pour pouvoir
	// regrouper ra et rb en rr.
	pendingA, pendingB := 0, 0
	for toPush > 0 {
		value := p.A[pendingA]
		if keep[value] {
			pendingA++
			continue
		}
		p.rotate(pendingA, pendingB)
		p.do(stack.PB, 1)
		toPush--
		pendingA, pendingB = 0, 0
		if value < size/2 && len(p.B) > 1 {
			pendingB = 1
		}
	}
	p.rotate(0, pendingB)
}

// insertCheapest ramène dans a l'élément de b qui demande le moins de rotations.
func (p *program) insertCheapest() {
	targets := insertPositions(p.A, len(p.A)+len(p.B))

	bestCost, bestA, bestB := -1, 0, 0
	for i, value := range p.B {
		ra, rb, cost := cheapestRotation(targets[value], len(p.A), i, len(p.B))
		if bestCost < 0 || cost < bestCost {
			bestCost, bestA, bestB = cost, ra, rb
		}
	}
	p.rotate(bestA, bestB)
	p.do(stack.PA, 1)
}

// insertPositions donne, pour chaque rang de 0 à size-1, la position dans a
// devant laquelle il faut l'insérer : celle du plus petit élément plus grand
// que lui ou, s'il n'y en a pas, celle du minimum de a.
// a doit être triée à une rotation près.
func insertPositions(a []int, size int) []int {
	position := make([]int, size)
	for i := range position {
		position[i] = -1
	}
	minIndex := 0
	for i, v := range a {
		position[v] = i
		if v < a[minIndex] {
			minIndex = i
		}
	}

	next := minIndex
	for v := size - 1; v >= 0; v-- {
		if position[v] >= 0 {
			next = position[v]
		} else {
			position[v] = next
		}
	}
	return position
}

// cheapestRotation calcule les rotations qui amènent au sommet l'élément
// d'indice i de a et celui d'indice j de b, ainsi que leur coût. Chaque pile
// peut tourner dans les deux sens : les 4 combinaisons sont comparées.
func cheapestRotation(i, sizeA, j, sizeB int) (ra, rb, cost int) {
	cost = -1
	for _, a := range [2]int{i, i - sizeA} {
		for _, b := range [2]int{j, j - sizeB} {
			c := abs(a) + abs(b)
			if (a > 0) == (b > 0) { // même sens : rr ou rrr
				c = max(abs(a), abs(b))
			}
			if cost < 0 || c < cost {
				ra, rb, cost = a, b, c
			}
		}
	}
	return ra, rb, cost
}

// longestIncreasing renvoie l'ensemble des valeurs de la plus longue suite
// croissante de a. La pile étant circulaire, tous les points de départ sont
// essayés.
func longestIncreasing(a []int) map[int]bool {
	var best []int
	for start := range a {
		rotated := append(append([]int(nil), a[start:]...), a[:start]...)
		if seq := increasingSubsequence(rotated); len(seq) > len(best) {
			best = seq
		}
	}

	keep := make(map[int]bool, len(best))
	for _, v := range best {
		keep[v] = true
	}
	return keep
}

// increasingSubsequence renvoie la plus longue sous-suite croissante de values
// en O(n log n).
func increasingSubsequence(values []int) []int {
	var tails []int                      // tails[k] : indice de la plus petite fin d'une suite de longueur k+1
	previous := make([]int, len(values)) // élément précédent dans la suite

	for i, v := range values {
		k := sort.Search(len(tails), func(k int) bool { return values[tails[k]] >= v })
		previous[i] = -1
		if k > 0 {
			previous[i] = tails[k-1]
		}
		if k == len(tails) {
			tails = append(tails, i)
		} else {
			tails[k] = i
		}
	}

	if len(tails) == 0 {
		return nil
	}
	seq := make([]int, len(tails))
	for i, k := tails[len(tails)-1], len(seq)-1; k >= 0; i, k = previous[i], k-1 {
		seq[k] = values[i]
	}
	return seq
}

// shortest convertit une rotation de i positions vers le haut en la rotation
// équivalente la plus courte, négative si elle va vers le bas.
func shortest(i, size int) int {
	if i > size/2 {
		return i - size
	}
	return i
}

func indexOf(s []int, value int) int {
	for i, v := range s {
		if v == value {
			return i
		}
	}
	return -1
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
