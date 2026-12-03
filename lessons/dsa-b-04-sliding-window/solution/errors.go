package main

// At: kuzatuv boshidan o'tgan soniya, ≥0; kirish At bo'yicha kamaymaydi.
type Event struct {
	At     int64
	Failed bool
}

func countErrors(n int, at func(int) Event) []int {
	out := make([]int, n)
	left, failures := 0, 0
	for right := 0; right < n; right++ {
		current := at(right)
		if current.Failed {
			failures++
		}
		for left <= right {
			old := at(left)
			if old.At > current.At-60 {
				break
			}
			if old.Failed {
				failures--
			}
			left++
		}
		out[right] = failures
	}
	return out
}
