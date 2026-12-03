package main

import (
	"dsa"
	"dsa/bigo"
	"flag"
	"os"
	"testing"
)

func main() {
	testing.Init()
	prefix := flag.Bool("prefix", false, "prefix yechimi")
	flag.Parse() // -test.benchtime: bigo testing.Benchmark tomonidan ishlatiladi.
	type input struct {
		nums    []int
		queries [][2]int
	}
	bigo.Doubling(os.Stdout, 64, func(n int) input {
		a := make([]int, n)
		q := make([][2]int, n)
		for i := range a {
			a[i] = i%11 - 5
			q[i] = [2]int{0, n - 1}
		}
		return input{a, q}
	}, func(in input) bool { return dsa.RangeBatch(in.nums, in.queries, *prefix) == 0 })
}
