package main

/**
1606. Find Servers That Handled Most Number of Requests
*/

type Server struct {
	freeTime int
	index    int
}

type BusyServer []Server

func (h BusyServer) Len() int {
	return len(h)
}
func (h BusyServer) Less(i, j int) bool {
	return h[i].freeTime < h[j].freeTime
}
func (h BusyServer) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}
func (h *BusyServer) Push(x interface{}) {
	*h = append(*h, x.(Server))
}
func (h *BusyServer) Pop() interface{} {
	old := *h
	x := old[len(old)-1]
	*h = old[0 : len(old)-1]
	return x
}

func busiestServers(k int, arrival []int, load []int) []int {

}
