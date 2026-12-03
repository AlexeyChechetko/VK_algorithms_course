package task1

func hasCycle(graph [][]int) bool {
	visited := make([]bool, len(graph))

	var dfs func(vertex, parent int) bool
	dfs = func(vertex, parent int) bool {
		visited[vertex] = true
		for _, neighbor := range graph[vertex] {
			if neighbor == parent {
				// Пропускаем только обратную запись ребра, по которому пришли
				parent = -1
				continue
			}
			if visited[neighbor] || dfs(neighbor, vertex) {
				return true
			}
		}
		return false
	}

	for vertex := range graph {
		if !visited[vertex] && dfs(vertex, -1) {
			return true
		}
	}
	return false
}

func hasCycleDirected(graph [][]int) bool {
	const (
		white = iota
		gray
		black
	)
	color := make([]int, len(graph))

	var dfs func(vertex int) bool
	dfs = func(vertex int) bool {
		color[vertex] = gray
		for _, neighbor := range graph[vertex] {
			switch color[neighbor] {
			case gray:
				return true
			case white:
				if dfs(neighbor) {
					return true
				}
			}
		}
		color[vertex] = black
		return false
	}

	for vertex := range graph {
		if color[vertex] == white && dfs(vertex) {
			return true
		}
	}
	return false
}
