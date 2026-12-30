package main

import "sort"

type UnionFind struct {
	Roots    []int
	Sizes    []int
	Names    []string
	EmailMap []map[string]bool
}

func NewUnionFind(accounts [][]string) *UnionFind {
	uf := UnionFind{
		Roots:    make([]int, len(accounts)),
		Sizes:    make([]int, len(accounts)),
		Names:    make([]string, len(accounts)),
		EmailMap: make([]map[string]bool, len(accounts)),
	}
	for i := 0; i < len(accounts); i++ {
		uf.Roots[i] = i
		uf.Names[i] = accounts[i][0]
		account := accounts[i]
		uf.EmailMap[i] = make(map[string]bool)
		for j := 1; j < len(account); j++ {
			uf.EmailMap[i][account[j]] = true
		}
	}
	return &uf
}

func (uf *UnionFind) Root(p int) int {
	if uf.Roots[p] == p {
		return p
	}
	return uf.Root(uf.Roots[p])
}

func (uf *UnionFind) Union(p, q int) {
	pRoot := uf.Root(p)
	qRoot := uf.Root(q)
	if pRoot == qRoot {
		return
	}
	if uf.Sizes[pRoot] < uf.Sizes[qRoot] {
		uf.Roots[pRoot] = qRoot
		uf.Sizes[qRoot] += uf.Sizes[pRoot]
		uf.mergeEmails(pRoot, qRoot)
	} else {
		uf.Roots[qRoot] = pRoot
		uf.Sizes[pRoot] += uf.Sizes[qRoot]
		uf.mergeEmails(qRoot, pRoot)
	}
}

func (uf *UnionFind) mergeEmails(from int, to int) {
	for email := range uf.EmailMap[from] {
		uf.EmailMap[to][email] = true
	}
}

func (uf *UnionFind) Size() int {
	size := 0
	for i := 0; i < len(uf.Roots); i++ {
		if uf.Roots[i] == i {
			size++
		}
	}
	return size
}

func accountsMerge(accounts [][]string) [][]string {
	unionFind := NewUnionFind(accounts)
	emailMap := make(map[string]int)
	for i := 0; i < len(accounts); i++ {
		for j := 1; j < len(accounts[i]); j++ {
			email := accounts[i][j]
			if root, ok := emailMap[email]; ok {
				unionFind.Union(root, i)
			} else {
				emailMap[email] = i
			}
		}
	}
	size := unionFind.Size()
	result := make([][]string, size)
	j := 0
	for i := 0; i < len(unionFind.Roots); i++ {
		if unionFind.Roots[i] == i {
			result[j] = make([]string, len(unionFind.EmailMap[i])+1)
			result[j][0] = unionFind.Names[i]
			k := 1
			for email := range unionFind.EmailMap[i] {
				result[j][k] = email
				k++
			}
			sort.Strings(result[j][1:])
			j++
		}
	}
	return result
}
