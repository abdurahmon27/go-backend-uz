package main

import (
	"dsa/stress"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// ---------------------------------------------------------------- darsdagi kod (206, 141, 142)

func TestReverse(t *testing.T) {
	for _, vals := range [][]int{nil, {100}, {100, 200}, {100, 200, 300}} {
		head, _ := fromSlice(vals, -1)
		want := slices.Clone(vals)
		slices.Reverse(want)
		if got := values(reverseList(head), 100); !slices.Equal(got, want) {
			t.Fatalf("reverseList(%v): %v kutilgan, %v qaytdi", vals, want, got)
		}
	}
	// oracle: slices.Reverse — roʻyxat kodi bilan umumiy joyi yoʻq
	stress.Check(t, 206, 2000, func(r *rand.Rand) listCase {
		c := randomCase(r, 30)
		c.Pos = -1
		return c
	}, func(c listCase) string {
		head, _ := fromSlice(c.Vals, -1)
		return fmt.Sprint(values(reverseList(head), 100))
	}, func(c listCase) string {
		v := slices.Clone(c.Vals)
		slices.Reverse(v)
		if v == nil {
			v = []int{}
		}
		return fmt.Sprint(v)
	})
	head := buildInOrder(1000)
	if a := testing.AllocsPerRun(100, func() { head = reverseList(head) }); a != 0 {
		t.Fatalf("reverseList har chaqiruvda %.0f marta xotira ajratdi, 0 kutilgan", a)
	}
}

func TestCycle(t *testing.T) {
	vals := []int{10, 20, 30, 40, 50}
	head, nodes := fromSlice(vals, 2)
	if got := detectCycle(head); got != nodes[2] {
		t.Fatalf("detectCycle(%s): 30 li tugun kutilgan, %d-indeks qaytdi", show(vals, 2), indexOf(nodes, got))
	}
	// oracle: koʻrilgan tugunlar map'i (detectCycleMap); javob halqa boshining indeksi (-1 = halqa yoʻq)
	stress.Check(t, 142, 5000, func(r *rand.Rand) listCase { return randomCase(r, 40) },
		func(c listCase) string {
			head, nodes := fromSlice(c.Vals, c.Pos)
			nexts := make([]*ListNode, len(nodes))
			for i, p := range nodes {
				nexts[i] = p.Next
			}
			got := indexOf(nodes, detectCycle(head))
			if hasCycle(head) != (got >= 0) {
				return "hasCycle va detectCycle bir-biriga zid"
			}
			for i, p := range nodes {
				if p.Next != nexts[i] || p.Val != c.Vals[i] {
					return "roʻyxat oʻzgartirildi"
				}
			}
			return fmt.Sprint(got)
		}, func(c listCase) string {
			head, nodes := fromSlice(c.Vals, c.Pos)
			return fmt.Sprint(indexOf(nodes, detectCycleMap(head)))
		})
	head, _ = fromSlice(make([]int, 1000), 500)
	if a := testing.AllocsPerRun(100, func() { detectCycle(head) }); a != 0 {
		t.Fatalf("detectCycle har chaqiruvda %.0f marta xotira ajratdi, 0 kutilgan", a)
	}
}

// ---------------------------------------------------------------- vazifa: LeetCode 234 (TASK.md)

// palindromeOracle — oracle: qiymatlarni slice'ga yigʻib solishtiradi (vazifa kodidan mustaqil).
func palindromeOracle(vals []int) bool {
	for i := range len(vals) / 2 {
		if vals[i] != vals[len(vals)-1-i] {
			return false
		}
	}
	return true
}

// checkPalindrome isPalindrome ni chaqiradi va roʻyxat oʻz holiga qaytganini tekshiradi.
func checkPalindrome(t *testing.T, vals []int) bool {
	t.Helper()
	head, nodes := fromSlice(vals, -1)
	got := isPalindrome(head)
	for i, p := range nodes {
		var want *ListNode
		if i+1 < len(nodes) {
			want = nodes[i+1]
		}
		if p.Next != want {
			t.Fatalf("TASK.md: isPalindrome(%v) dan keyin roʻyxat oʻzgarib qoldi: %d-indeksdagi tugunning Next'i boshqa joyni koʻrsatyapti; "+
				"teskari qilingan yarmini qaytadan teskari qiling (erta return tiklashni oʻtkazib yubormasin)", vals, i)
		}
		if p.Val != vals[i] {
			t.Fatalf("TASK.md: isPalindrome(%v) dan keyin %d-indeksdagi tugunning Val'i %d boʻlib qoldi, %d edi: qiymatlarni oʻzgartirmang", vals, i, p.Val, vals[i])
		}
	}
	return got
}

func TestPalindrome(t *testing.T) {
	cases := []struct {
		vals []int
		want bool
	}{
		{[]int{3, 1, 4, 1, 3}, true},
		{[]int{3, 1, 4, 4, 1, 3}, true},
		{[]int{3, 1, 4, 3}, false},
		{[]int{7}, true},
		{[]int{7, 7}, true},
		{[]int{7, 8}, false},
		{[]int{1, 2, 1, 1}, false},
		{nil, true},
	}
	for _, c := range cases {
		if got := checkPalindrome(t, c.vals); got != c.want {
			t.Fatalf("TASK.md: isPalindrome(%v): %v kutilgan, %v qaytdi", c.vals, c.want, got)
		}
	}
	r := rand.New(rand.NewPCG(234, 234))
	for i := range 3000 {
		n := 1 + r.IntN(20)
		vals := make([]int, n)
		for j := range vals {
			vals[j] = r.IntN(3)
		}
		if r.IntN(2) == 0 { // yarmida palindrom yasaymiz
			for j := range n / 2 {
				vals[n-1-j] = vals[j]
			}
		}
		want := palindromeOracle(vals)
		if got := checkPalindrome(t, vals); got != want {
			t.Fatalf("TASK.md: seed 234, %d-urinish: isPalindrome(%v): %v kutilgan, %v qaytdi", i+1, vals, want, got)
		}
	}
}

func TestPalindromeXotira(t *testing.T) {
	// 1000 va 100 000 (asl masalaning eng kattasi) tugun: stack'dagi qatʼiy massiv ham, oldindan
	// sigʻim berilgan slice ham katta n'da heap'ga chiqadi yoki sigʻmaydi.
	for _, n := range []int{1000, 100_000} {
		vals := make([]int, n)
		for i := range n / 2 {
			vals[i], vals[n-1-i] = i%10, i%10
		}
		head, _ := fromSlice(vals, -1)
		a := testing.AllocsPerRun(20, func() { isPalindrome(head) })
		if a != 0 {
			t.Fatalf("TASK.md: isPalindrome %d tugunli roʻyxatda har chaqiruvda %.0f marta xotira ajratdi "+
				"(qiymatlarni koʻchirish = O(n) qoʻshimcha xotira). Vazifa O(1) qoʻshimcha xotira: 0 ajratish kutilgan", n, a)
		}
		if !isPalindrome(head) {
			t.Fatalf("TASK.md: %d tugunli palindromda false qaytdi", n)
		}
	}
}
