package main

// Instrumented copies: tests compare results against production functions.
func dailyCounts(a []int, mono bool) ([]int, int, int, int) {
	out := make([]int, len(a))
	comparisons, push, pop := 0, 0, 0
	if !mono {
		for i := range a {
			for j := i + 1; j < len(a); j++ {
				comparisons++
				if a[j] > a[i] {
					out[i] = j - i
					break
				}
			}
		}
		return out, comparisons, 0, 0
	}
	st := make([]int, 0, len(a))
	for i, x := range a {
		for len(st) > 0 {
			j := st[len(st)-1]
			comparisons++
			if x <= a[j] {
				break
			}
			st = st[:len(st)-1]
			pop++
			out[j] = i - j
		}
		st = append(st, i)
		push++
	}
	return out, comparisons, push, pop
}
