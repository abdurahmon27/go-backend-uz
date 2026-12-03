package main

func priceSpan(n int, atMost func(old, current int) bool) []int {
	out := make([]int, n)
	pending := make([]int, 0, n)
	for i := range n {
		for len(pending) > 0 && atMost(pending[len(pending)-1], i) {
			pending = pending[:len(pending)-1]
		}
		out[i] = i + 1
		if len(pending) > 0 {
			out[i] = i - pending[len(pending)-1]
		}
		pending = append(pending, i)
	}
	return out
}
