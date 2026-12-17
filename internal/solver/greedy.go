package solver

import "push-swap/internal/stack"

// program garde les piles et la liste des instructions déjà exécutées.
type program struct {
	*stack.Stacks
	ops []stack.Op
}

func (p *program) do(op stack.Op) {
	p.Exec(op)
	p.ops = append(p.ops, op)
}

// solveGreedy est utilisée pour les grandes piles.
func solveGreedy(s *stack.Stacks) []stack.Op {
	p := &program{Stacks: s}

	p.pushToB()
	for len(p.B) > 0 {
		p.insertCheapest()
	}
	// on remet le plus petit en haut
	min := indexOfMin(p.A)
	p.rotate(shortest(min, len(p.A)), 0)
	return p.ops
}

// pushToB garde dans a les nombres déjà dans l'ordre et envoie les autres dans b.
func (p *program) pushToB() {
	size := len(p.A)
	keep := longestIncreasing(p.A)
	toPush := size - len(keep)

	for toPush > 0 {
		value := p.A[0]
		if keep[value] {
			p.do(stack.RA)
			continue
		}
		p.do(stack.PB)
		toPush--
		// les petits nombres vont au fond de b
		if value < size/2 {
			p.do(stack.RB)
		}
	}
}

// insertCheapest remet dans a le nombre de b qui coûte le moins de rotations.
func (p *program) insertCheapest() {
	bestCost, bestA, bestB := -1, 0, 0
	for i, value := range p.B {
		target := findTarget(p.A, value)
		ra, rb, cost := cheapestRotation(target, len(p.A), i, len(p.B))
		if bestCost == -1 || cost < bestCost {
			bestCost, bestA, bestB = cost, ra, rb
		}
	}
	p.rotate(bestA, bestB)
	p.do(stack.PA)
}

// rotate tourne a et b. Positif = ra/rb, négatif = rra/rrb.
func (p *program) rotate(ra, rb int) {
	for ra > 0 && rb > 0 {
		p.do(stack.RR)
		ra--
		rb--
	}
	for ra < 0 && rb < 0 {
		p.do(stack.RRR)
		ra++
		rb++
	}
	for ; ra > 0; ra-- {
		p.do(stack.RA)
	}
	for ; ra < 0; ra++ {
		p.do(stack.RRA)
	}
	for ; rb > 0; rb-- {
		p.do(stack.RB)
	}
	for ; rb < 0; rb++ {
		p.do(stack.RRB)
	}
}

// findTarget cherche dans a le plus petit nombre plus grand que value.
// S'il n'y en a pas, value doit se placer devant le minimum.
func findTarget(a []int, value int) int {
	target := -1
	for i, v := range a {
		if v > value && (target == -1 || v < a[target]) {
			target = i
		}
	}
	if target == -1 {
		return indexOfMin(a)
	}
	return target
}

// cheapestRotation teste les 4 combinaisons de sens pour amener l'élément i
// de a et l'élément j de b en haut, et garde la moins chère.
func cheapestRotation(i, sizeA, j, sizeB int) (ra, rb, cost int) {
	cost = -1
	for _, a := range []int{i, i - sizeA} {
		for _, b := range []int{j, j - sizeB} {
			c := abs(a) + abs(b)
			if (a > 0 && b > 0) || (a < 0 && b < 0) {
				// même sens, donc on utilise rr ou rrr
				c = max(abs(a), abs(b))
			}
			if cost == -1 || c < cost {
				ra, rb, cost = a, b, c
			}
		}
	}
	return ra, rb, cost
}

// longestIncreasing renvoie les nombres de la plus longue suite croissante,
// en partant du minimum.
func longestIncreasing(a []int) map[int]bool {
	min := indexOfMin(a)
	values := append([]int{}, a[min:]...)
	values = append(values, a[:min]...)

	length := make([]int, len(values))   // longueur de la suite qui finit en i
	previous := make([]int, len(values)) // élément d'avant dans cette suite
	best := 0
	for i := range values {
		length[i] = 1
		previous[i] = -1
		for j := 0; j < i; j++ {
			if values[j] < values[i] && length[j]+1 > length[i] {
				length[i] = length[j] + 1
				previous[i] = j
			}
		}
		if length[i] > length[best] {
			best = i
		}
	}

	keep := make(map[int]bool)
	for i := best; i != -1; i = previous[i] {
		keep[values[i]] = true
	}
	return keep
}

// shortest choisit le sens de rotation le plus court.
func shortest(i, size int) int {
	if i > size/2 {
		return i - size
	}
	return i
}

func indexOfMin(s []int) int {
	min := 0
	for i := range s {
		if s[i] < s[min] {
			min = i
		}
	}
	return min
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
