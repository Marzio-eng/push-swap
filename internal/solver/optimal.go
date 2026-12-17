package solver

import "push-swap/internal/stack"

// step mémorise comment un état a été atteint : depuis quel état, et par
// quelle instruction.
type step struct {
	from string
	op   stack.Op
}

// solveOptimal fait un parcours en largeur (BFS) de tous les états possibles.
// Les états sont visités par nombre d'instructions croissant : le premier état
// trié rencontré donne donc une solution de longueur minimale.
func solveOptimal(start *stack.Stacks) []stack.Op {
	startKey := key(start)
	visited := map[string]step{startKey: {}}
	queue := []*stack.Stacks{start}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		currentKey := key(current)

		if current.Sorted() {
			return path(visited, startKey, currentKey)
		}
		for _, op := range stack.Ops {
			next := current.Clone()
			next.Exec(op)
			nextKey := key(next)
			if _, seen := visited[nextKey]; !seen {
				visited[nextKey] = step{from: currentKey, op: op}
				queue = append(queue, next)
			}
		}
	}
	return nil // impossible : toute pile peut être triée
}

// key encode les deux piles dans une chaîne, utilisable comme clé de map.
func key(s *stack.Stacks) string {
	const separator = 0xFF
	k := make([]byte, 0, len(s.A)+len(s.B)+1)
	for _, v := range s.A {
		k = append(k, byte(v))
	}
	k = append(k, separator)
	for _, v := range s.B {
		k = append(k, byte(v))
	}
	return string(k)
}

// path remonte de l'état final à l'état initial, puis remet les instructions
// dans le bon ordre.
func path(visited map[string]step, start, end string) []stack.Op {
	var ops []stack.Op
	for k := end; k != start; k = visited[k].from {
		ops = append(ops, visited[k].op)
	}
	for i, j := 0, len(ops)-1; i < j; i, j = i+1, j-1 {
		ops[i], ops[j] = ops[j], ops[i]
	}
	return ops
}
