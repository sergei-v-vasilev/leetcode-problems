package main

import (
	"container/heap"
	"slices"
)

/**
502. IPO
*/

type Project struct {
	profit  int
	capital int
}

type ProjectQueue []Project

func (h ProjectQueue) Len() int {
	return len(h)
}
func (h ProjectQueue) Less(i, j int) bool {
	return h[j].profit < h[i].profit
}
func (h ProjectQueue) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}
func (h *ProjectQueue) Push(x interface{}) {
	*h = append(*h, x.(Project))
}
func (h *ProjectQueue) Pop() interface{} {
	old := *h
	x := old[len(old)-1]
	*h = old[0 : len(old)-1]
	return x
}

// k = 2, w = 0
// profits = [1,2,3]
// capital = [0,1,1]
func findMaximizedCapital(k int, w int, profits []int, capital []int) int {
	projects := make([]Project, len(profits))
	for i, profit := range profits {
		projects[i] = Project{profit: profit, capital: capital[i]}
	}
	slices.SortFunc(projects, func(a, b Project) int {
		if a.capital == b.capital {
			return b.profit - a.profit
		} else {
			return a.capital - b.capital
		}
	})

	projectQueue := make(ProjectQueue, len(projects))
	i := 0
	for i < len(projects) && projects[i].capital <= w {
		heap.Push(&projectQueue, projects[i])
		i++
	}
	numberProjects := 0
	for projectQueue.Len() > 0 && numberProjects < k {
		project := heap.Pop(&projectQueue).(Project)
		w += project.profit
		numberProjects++
		for i < len(projects) && projects[i].capital <= w {
			heap.Push(&projectQueue, projects[i])
			i++
		}
	}
	return w
}
