package task3

import (
	"container/heap"
	"math"
)

type Edge struct {
	To     int
	Weight int
}

type priorityQueue struct {
	vertices []int
	distance []int
	position []int
}

func (pq priorityQueue) Len() int {
	return len(pq.vertices)
}

func (pq priorityQueue) Less(i, j int) bool {
	return pq.distance[pq.vertices[i]] < pq.distance[pq.vertices[j]]
}

func (pq priorityQueue) Swap(i, j int) {
	pq.vertices[i], pq.vertices[j] = pq.vertices[j], pq.vertices[i]
	pq.position[pq.vertices[i]] = i
	pq.position[pq.vertices[j]] = j
}

func (pq *priorityQueue) Push(value any) {
	vertex := value.(int)
	pq.position[vertex] = len(pq.vertices)
	pq.vertices = append(pq.vertices, vertex)
}

func (pq *priorityQueue) Pop() any {
	last := len(pq.vertices) - 1
	vertex := pq.vertices[last]
	pq.vertices = pq.vertices[:last]
	pq.position[vertex] = -1
	return vertex
}

// dijkstra возвращает расстояния и предшественников на кратчайших путях
// Значение -1 обозначает отсутствие расстояния или предшественника
func dijkstra(graph [][]Edge, source int) (distance, previous []int) {
	distance = make([]int, len(graph))
	previous = make([]int, len(graph))
	for vertex := range graph {
		distance[vertex] = -1
		previous[vertex] = -1
	}

	pq := priorityQueue{
		vertices: make([]int, 0, len(graph)),
		distance: distance,
		position: make([]int, len(graph)),
	}
	distance[source] = 0
	heap.Push(&pq, source)

	for pq.Len() > 0 {
		vertex := heap.Pop(&pq).(int)
		for _, edge := range graph[vertex] {
			candidate := distance[vertex] + edge.Weight
			neighbor := edge.To
			firstVisit := distance[neighbor] == -1
			if !firstVisit && candidate >= distance[neighbor] {
				continue
			}

			distance[neighbor] = candidate
			previous[neighbor] = vertex
			if firstVisit {
				heap.Push(&pq, neighbor)
			} else {
				heap.Fix(&pq, pq.position[neighbor])
			}
		}
	}
	return distance, previous
}
