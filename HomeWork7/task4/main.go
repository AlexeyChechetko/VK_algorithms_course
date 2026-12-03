package task4

func isBipartite(graph [][]int) bool {
	const (
		uncolored = 0
		red       = 1
	)
	color := make([]int, len(graph))
	queue := make([]int, 0, len(graph))

	for start := range graph {
		if color[start] != uncolored {
			continue
		}

		color[start] = red
		queue = append(queue[:0], start)
		for head := 0; head < len(queue); head++ {
			vertex := queue[head]
			for _, neighbor := range graph[vertex] {
				switch color[neighbor] {
				case uncolored:
					color[neighbor] = -color[vertex]
					queue = append(queue, neighbor)
				case color[vertex]:
					return false
				}
			}
		}
	}
	return true
}
