package _go

import (
	"container/list"
	"fmt"
	"strconv"
	"strings"
)

/*
*
449. Serialize and Deserialize BST
*/

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}
type Codec struct {
}

func CConstructor() Codec {
	return Codec{}
}

// Serializes a tree to a single string.
func (this *Codec) serialize(root *TreeNode) string {
	if root == nil {
		return ""
	}
	l := list.New()
	s := list.New()
	l.PushBack(root)
	for l.Len() != 0 {
		e := l.Front()
		l.Remove(e)
		node := e.Value.(*TreeNode)
		if node == nil {
			s.PushBack("n")
		} else {
			node := e.Value.(*TreeNode)
			s.PushBack(node.Val)
			l.PushBack(node.Left)
			l.PushBack(node.Right)
		}
	}
	return ListString(s, ",")
}

// Deserializes your encoded data to tree.
func (this *Codec) deserialize(data string) *TreeNode {
	if len(data) == 0 {
		return nil
	}
	l := list.New()
	runes := strings.Split(data, ",")
	n, _ := strconv.Atoi(runes[0])
	root := &TreeNode{Val: n}
	l.PushFront(root)
	i := 1
	for l.Len() > 0 {
		node := l.Front()
		l.Remove(node)
		treeNode := node.Value.(*TreeNode)
		if i < len(runes) && runes[i] != "n" {
			n, _ := strconv.Atoi(runes[i])
			treeNode.Left = &TreeNode{Val: n}
			l.PushBack(treeNode.Left)
		}
		if i+1 < len(runes) && runes[i+1] != "n" {
			n, _ := strconv.Atoi(runes[i+1])
			treeNode.Right = &TreeNode{Val: n}
			l.PushBack(treeNode.Right)
		}
		i += 2
	}
	return root
}

func ListString(l *list.List, sep string) string {
	var sb strings.Builder
	for e := l.Front(); e != nil; e = e.Next() {
		if e != l.Front() {
			sb.WriteString(sep)
		}
		fmt.Fprint(&sb, e.Value)
	}
	return sb.String()
}
