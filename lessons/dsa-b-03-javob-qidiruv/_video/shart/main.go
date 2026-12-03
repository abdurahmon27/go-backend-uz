// go run ./_video/shart — Get'dagi shart: «vaqti t dan katta» (>) va «katta yoki teng» (>=).
// Narx 20-daqiqada 13500 ga oʻzgargan. 20-daqiqada amaldagi narx — 13500.
package main

import "fmt"

func firstTrue(n int, f func(int) bool) int {
	i, j := 0, n
	for i < j {
		h := int(uint(i+j) >> 1)
		if !f(h) {
			i = h + 1
		} else {
			j = h
		}
	}
	return i
}

type entry struct {
	t     int
	value string
}

// get: orEqual = true boʻlsa shart hist[i].t >= t (xato), aks holda hist[i].t > t (videodagi).
func get(hist []entry, t int, orEqual bool) string {
	i := firstTrue(len(hist), func(pos int) bool {
		if orEqual {
			return hist[pos].t >= t
		}
		return hist[pos].t > t
	})
	if i == 0 {
		return ""
	}
	return hist[i-1].value
}

func main() {
	hist := []entry{{10, "12000"}, {20, "13500"}, {30, "11000"}}
	fmt.Println(">= :", get(hist, 25, true), get(hist, 20, true))
	fmt.Println(">  :", get(hist, 25, false), get(hist, 20, false))
}
