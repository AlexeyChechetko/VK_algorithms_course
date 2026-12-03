package task2

func isTree(graph [][]int) bool {
	if len(graph) == 0 {
		return false
	}

	// Каждое неориентированное ребро занимает две записи в списках смежности
	entries := 0
	for _, neighbors := range graph {
		entries += len(neighbors)
	}
	if entries != 2*(len(graph)-1) {
		return false
	}

	visited := make([]bool, len(graph))
	var dfs func(vertex int) int
	dfs = func(vertex int) int {
		visited[vertex] = true
		count := 1
		for _, neighbor := range graph[vertex] {
			if !visited[neighbor] {
				count += dfs(neighbor)
			}
		}
		return count
	}

	return dfs(0) == len(graph)
}
