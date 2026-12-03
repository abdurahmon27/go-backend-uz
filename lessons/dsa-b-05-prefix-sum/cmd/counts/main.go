// Deterministik instrumentlangan algoritmlar: haqiqiy natija + amal hisoblagichi.
package main

import "fmt"

func main() {
	fmt.Println("n scan-add prefix-arith sub-brute sub-map product-brute product-fast quota-brute quota-diff query-ops limit-checks")
	for _, n := range []int{64, 128, 256, 512, 1024, 2048, 4096, 10000} {
		a := make([]int, n)
		for i := range a {
			a[i] = 1 - 2*(i%2)
		}
		var scan, pre, sb, sm, pb, pf, qb, qd int64
		totalSlow, totalFast := 0, 0
		for range n {
			sum := 0
			for _, x := range a {
				sum += x
				scan++
			}
			totalSlow += sum
		}
		p := make([]int, n+1)
		for i, x := range a {
			p[i+1] = p[i] + x
			pre++
		}
		for range n {
			totalFast += p[n] - p[0]
			pre++
		}
		if totalSlow != totalFast {
			panic("303 natijalar farqli")
		}
		slowCount, fastCount := 0, 0
		for l := range a {
			sum := 0
			for r := l; r < n; r++ {
				sum += a[r]
				sb++
				if sum == 0 {
					slowCount++
				}
			}
		}
		freq := map[int]int{0: 1}
		sum := 0
		for _, x := range a {
			sum += x
			fastCount += freq[sum]
			sm++
			old := freq[sum]
			sm++
			freq[sum] = old + 1
			sm++
		}
		if slowCount != fastCount {
			panic("560 natijalar farqli")
		}
		slowProduct, fastProduct := make([]int, n), make([]int, n)
		for i := range a {
			slowProduct[i] = 1
			for j, x := range a {
				if i != j {
					slowProduct[i] *= x
					pb++
				}
			}
		}
		left := 1
		for i, x := range a {
			fastProduct[i] = left
			left *= x
			pf++
		}
		right := 1
		for i := n - 1; i >= 0; i-- {
			fastProduct[i] *= right
			right *= a[i]
			pf += 2
		}
		for i := range a {
			if slowProduct[i] != fastProduct[i] {
				panic("238 natijalar farqli")
			}
		}
		slowQuota, fastQuota := make([]int, n), make([]int, n)
		diff := make([]int, n+1)
		for range n {
			for i := range slowQuota {
				slowQuota[i] += 7
				qb++
			}
		}
		for range n {
			diff[0] += 7
			diff[n] -= 7
			qd += 2
		}
		running := 0
		for i := range fastQuota {
			running += diff[i]
			fastQuota[i] = running
			qd++
		}
		for i := range a {
			if slowQuota[i] != fastQuota[i] {
				panic("kvota natijalar farqli")
			}
		}
		queryOps := 0
		v1 := p[n]
		queryOps++
		v2 := p[0]
		queryOps++
		answer := v1 - v2
		queryOps++
		if answer != p[n]-p[0] {
			panic("soʻrov notoʻgʻri")
		}
		checks, firstOver := 0, -1
		for day, value := range fastQuota {
			checks++
			if value > n*7 {
				firstOver = day
				break
			}
		}
		if firstOver != -1 {
			panic("tenglik oshish emas")
		}
		fmt.Println(n, scan, pre, sb, sm, pb, pf, qb, qd, queryOps, checks)
	}
}
