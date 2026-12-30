package main

type SegmentTreeNode struct {
	left, right, value  int
	leftNode, rightNode *SegmentTreeNode
}

type NumArray struct {
	root   *SegmentTreeNode
	values []int
}

func ConstructorNumArray(nums []int) NumArray {
	root := constructNode(0, len(nums)-1, nums)
	return NumArray{root: root, values: nums}
}

func (this *NumArray) Update(index int, val int) {
	this.updateNode(index, val, this.root)
	this.values[index] = val
}

func (this *NumArray) SumRange(left int, right int) int {
	return this.sumRangeNode(left, right, this.root)
}

func constructNode(left int, right int, nums []int) *SegmentTreeNode {
	if left == right {
		return &SegmentTreeNode{left: left, right: right, value: nums[left]}
	}
	mid := (left + right) / 2
	leftNode := constructNode(left, mid, nums)
	rightNode := constructNode(mid+1, right, nums)
	return &SegmentTreeNode{
		left:      left,
		right:     right,
		value:     leftNode.value + rightNode.value,
		leftNode:  leftNode,
		rightNode: rightNode,
	}
}

func (this *NumArray) updateNode(index int, val int, node *SegmentTreeNode) {
	node.value -= this.values[index]
	node.value += val
	if node.leftNode != nil && node.leftNode.left <= index && index <= node.leftNode.right {
		this.updateNode(index, val, node.leftNode)
	}
	if node.rightNode != nil && node.rightNode.left <= index && index <= node.rightNode.right {
		this.updateNode(index, val, node.rightNode)
	}
}

func (this *NumArray) sumRangeNode(left int, right int, node *SegmentTreeNode) int {
	if node.left == left && node.right == right {
		return node.value
	}
	val := 0
	if node.leftNode != nil {
		if node.leftNode.left <= left && left <= node.leftNode.right {
			nextRight := node.leftNode.right
			if right < nextRight {
				nextRight = right
			}
			val += this.sumRangeNode(left, nextRight, node.leftNode)
		}
	}
	if node.rightNode != nil {
		if node.rightNode.left <= right && right <= node.rightNode.right {
			nextLeft := node.rightNode.left
			if left > nextLeft {
				nextLeft = left
			}
			val += this.sumRangeNode(nextLeft, right, node.rightNode)
		}
	}
	return val
}
