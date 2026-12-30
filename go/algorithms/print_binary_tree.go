package main

import "strconv"

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// m = height + 1
// n = 2^m - 1.
func printTree(root *TreeNode) [][]string {
	height := calculateHeight(root)
	m := height
	n := 1<<height - 1
	result := make([][]string, m)
	for i := 0; i < m; i++ {
		result[i] = make([]string, n)
	}
	fillMatrix(0, (n-1)/2, root, result)
	return result
}

func calculateHeight(root *TreeNode) int {
	if root == nil {
		return 0
	}
	leftHeight := calculateHeight(root.Left)
	rightHeight := calculateHeight(root.Right)
	if leftHeight > rightHeight {
		return 1 + leftHeight
	}
	return 1 + rightHeight
}

func fillMatrix(row int, col int, root *TreeNode, matrix [][]string) {
	if root == nil {
		return
	}
	matrix[row][col] = strconv.Itoa(root.Val)
	if row == len(matrix)-1 {
		return
	}

	shift := 1 << (len(matrix) - row - 2)
	fillMatrix(row+1, col-shift, root.Left, matrix)
	fillMatrix(row+1, col+shift, root.Right, matrix)
}
