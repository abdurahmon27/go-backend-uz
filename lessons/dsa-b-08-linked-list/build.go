package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

// fromSlice vals dan roʻyxat yasaydi: tugunlar tartib bilan yaratiladi va shu tartibda ulanadi.
// pos ≥ 0 boʻlsa, oxirgi tugunning Next i pos-tugunga ulanadi (halqa); pos = -1 — halqasiz.
// Tugunlar slice'i ham qaytadi: testlar javobni indeks bilan solishtiradi.
func fromSlice(vals []int, pos int) (*ListNode, []*ListNode) {
	nodes := make([]*ListNode, len(vals))
	for i, v := range vals {
		nodes[i] = &ListNode{Val: v}
		if i > 0 {
			nodes[i-1].Next = nodes[i]
		}
	}
	if len(nodes) == 0 {
		return nil, nodes
	}
	if pos >= 0 {
		nodes[len(nodes)-1].Next = nodes[pos]
	}
	return nodes[0], nodes
}

// values halqasiz roʻyxat qiymatlari (halqali roʻyxatda limit tugunda toʻxtaydi).
func values(head *ListNode, limit int) []int {
	var out []int
	for p := head; p != nil && len(out) < limit; p = p.Next {
		out = append(out, p.Val)
	}
	return out
}

// indexOf tugunning nodes ichidagi indeksi; nil → -1.
func indexOf(nodes []*ListNode, x *ListNode) int {
	for i, p := range nodes {
		if p == x {
			return i
		}
	}
	return -1
}

// show — "[10 20 30]" yoki halqa boʻlsa "[10 20 30 → 20]".
func show(vals []int, pos int) string {
	s := fmt.Sprint(vals)
	if pos >= 0 {
		s = strings.TrimSuffix(s, "]") + fmt.Sprintf(" → %d]", vals[pos])
	}
	return s
}

// listCase — stress test kirishi: qiymatlar va halqa joyi (pos, -1 = halqasiz).
type listCase struct {
	Vals []int
	Pos  int
}

func (c listCase) String() string { return show(c.Vals, c.Pos) }

// randomCase — stress uchun: n 0 … maxN, qiymatlar kichik oraliqda (takrorlar tez-tez), pos -1 yoki 0 … n-1.
func randomCase(r *rand.Rand, maxN int) listCase {
	n := r.IntN(maxN + 1)
	vals := make([]int, n)
	for i := range vals {
		vals[i] = r.IntN(5)
	}
	pos := -1
	if n > 0 && r.IntN(3) > 0 {
		pos = r.IntN(n)
	}
	return listCase{vals, pos}
}
