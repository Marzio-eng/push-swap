package solver

import "push-swap/internal/stack"

// step retient d'où vient un état et avec quelle instruction.
type step struct {
	from string
	op   stack.Op
}

// solveOptimal teste tous les états possibles avec un BFS.
// Le premier état trié trouvé est forcément le plus court.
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
	return nil
}

// key transforme les deux piles en string pour servir de clé dans la map.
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

// path remonte du dernier état au premier puis inverse la liste.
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
