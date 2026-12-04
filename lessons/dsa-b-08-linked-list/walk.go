package main

import (
	"container/list"
	"math/rand/v2"
)

// sumSlice — slice boʻylab yigʻindi: keyingi element manzili oldindan maʼlum (i+1).
func sumSlice(s []int) int {
	sum := 0
	for _, v := range s {
		sum += v
	}
	return sum
}

// sumList — roʻyxat boʻylab yigʻindi: keyingi manzil p.Next ni oʻqigandagina maʼlum boʻladi.
func sumList(head *ListNode) int {
	sum := 0
	for p := head; p != nil; p = p.Next {
		sum += p.Val
	}
	return sum
}

// sumStd — container/list boʻylab yigʻindi; Value any, ichidagi int type assertion bilan olinadi.
func sumStd(l *list.List) int {
	sum := 0
	for e := l.Front(); e != nil; e = e.Next() {
		sum += e.Value.(int)
	}
	return sum
}

// buildInOrder — n tugun ketma-ket yaratiladi va shu tartibda ulanadi:
// Go allocator'i ularni odatda xotirada yonma-yon qoʻyadi (DSA-A.01, YonmaYon testi).
func buildInOrder(n int) *ListNode {
	head := &ListNode{}
	tail := head
	for i := range n {
		tail.Next = &ListNode{Val: i}
		tail = tail.Next
	}
	return head.Next
}

// buildShuffled — n tugun xuddi buildInOrder dagidek ketma-ket yaratiladi, lekin aralash tartibda
// ulanadi: roʻyxatdagi keyingi tugun xotirada uzoqda. Uzoq ishlagan dasturda qoʻshish/oʻchirishdan
// keyin roʻyxat shunday boʻladi; GC tugunlarni koʻchirmaydi (DSA-A.01, mgc.go).
func buildShuffled(n int, r *rand.Rand) *ListNode {
	nodes := make([]*ListNode, n)
	for i := range nodes {
		nodes[i] = &ListNode{}
	}
	order := tartib(n, r)
	for k := range n {
		nodes[order[k]].Val = k
		if k+1 < n {
			nodes[order[k]].Next = nodes[order[k+1]]
		}
	}
	if n == 0 {
		return nil
	}
	return nodes[order[0]]
}

// buildStd — container/list, n qiymat PushBack bilan.
func buildStd(n int) *list.List {
	l := list.New()
	for i := range n {
		l.PushBack(i)
	}
	return l
}

// tartib — 0 … n-1 sonlari aralash tartibda (DSA-A.01 Tartib).
func tartib(n int, r *rand.Rand) []int32 {
	t := make([]int32, n)
	for i := range t {
		t[i] = int32(i)
	}
	r.Shuffle(n, func(i, j int) { t[i], t[j] = t[j], t[i] })
	return t
}
