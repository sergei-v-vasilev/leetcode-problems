package main

import "math"
import "container/heap"

/*
*
3970. Shortest Path With At Most K Consecutive Identical Characters
*/
type Node struct {
	weight int64
	node   int
	count  int
}

type MinHeap []Node

func (h MinHeap) Len() int {
	return len(h)
}
func (h MinHeap) Less(i, j int) bool {
	return h[i].weight < h[j].weight
}
func (h MinHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}
func (h *MinHeap) Push(x interface{}) {
	*h = append(*h, x.(Node))
}
func (h *MinHeap) Pop() interface{} {
	old := *h
	x := old[len(old)-1]
	*h = old[0 : len(old)-1]
	return x
}

func shortestPath(n int, edges [][]int, labels string, k int) int {
	graph := createGraph(n, edges)

	weights := make([][]int64, n)
	for i := range weights {
		weights[i] = make([]int64, k+1)
	}
	for k := 0; k < len(weights); k++ {
		weight := weights[k]
		for i := 0; i < len(weight); i++ {
			weight[i] = math.MaxInt64
		}
	}

	priorityQueue := &MinHeap{}
	heap.Push(priorityQueue, Node{0, 0, 1})
	for priorityQueue.Len() > 0 {
		current := heap.Pop(priorityQueue).(Node)
		if current.node == n-1 {
			return int(current.weight)
		}

		for nextNode, weight := range graph[current.node] {
			nextCount := 1
			if labels[nextNode] == labels[current.node] {
				nextCount += current.count
			}
			if nextCount > k {
				continue
			}
			if weights[nextNode][nextCount] > int64(weight)+current.weight {
				weights[nextNode][nextCount] = int64(weight) + current.weight
				heap.Push(priorityQueue, Node{weights[nextNode][nextCount], nextNode, nextCount})
			}
		}
	}
	return -1
}

func createGraph(n int, edges [][]int) map[int]map[int]int {
	graph := make(map[int]map[int]int, n)
	for _, edge := range edges {
		if graph[edge[0]] == nil {
			graph[edge[0]] = make(map[int]int)
		}
		if graph[edge[0]][edge[1]] == 0 || graph[edge[0]][edge[1]] > edge[2] {
			graph[edge[0]][edge[1]] = edge[2]
		}
	}
	return graph
}
