package main

type ListNode struct {
	Val  int
	Next *ListNode
}

// 1 -> 2 -> 3 -> 4 -> 5
// 3 -> 2 -> 1 -> 4 -> 5
func reverseKGroup(head *ListNode, k int) *ListNode {
	if k == 1 {
		return head
	}
	start := head
	end := head
	var newHead *ListNode
	var previousGroupEnd *ListNode
	for end != nil {
		i := 0
		for end != nil && i < k {
			end = end.Next
			i++
		}
		if i == k {
			startGroup, endGroup := reverseKNodes(start, end)
			if newHead == nil {
				newHead = startGroup
			}
			if previousGroupEnd != nil {
				previousGroupEnd.Next = startGroup
			}
			previousGroupEnd = endGroup
		}
		start = end
	}
	return newHead
}

func reverseKNodes(start *ListNode, end *ListNode) (*ListNode, *ListNode) {
	next := start.Next
	start.Next = end
	isLast := false
	previous := start
	for !isLast {
		nextNext := next.Next
		next.Next = previous
		previous = next
		next = nextNext
		isLast = next == end
	}
	return previous, start
}
