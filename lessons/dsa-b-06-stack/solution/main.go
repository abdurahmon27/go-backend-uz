package main

import (
	"dsa/bigo"
	"flag"
	"fmt"
	"os"
	"testing"
)

func main() {
	mode := "demo"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	switch mode {
	case "demo":
		fmt.Println("qavs:", isValid("{[()()]}"), isValid("{[(])}"))
		m := Constructor()
		m.Push(7)
		m.Push(2)
		m.Push(2)
		m.Pop()
		fmt.Println("min:", m.GetMin())
		m.Pop()
		fmt.Println("min:", m.GetMin())
		fmt.Println("kun:", dailyTemperatures([]int{58, 61, 59, 64}))
	case "receiver":
		var empty BadStack[int]
		empty.Push(7)
		fmt.Println("nil Push len:", len(empty.data))
		spare := BadStack[int]{data: make([]int, 0, 2)}
		spare.Push(9)
		fmt.Println("spare Push len:", len(spare.data))
		fmt.Println("yashirin slot:", spare.data[:cap(spare.data)][0])
		var good Stack[int]
		good.Push(7)
		fmt.Println("pointer Push len:", good.Len())
	case "costs":
		fmt.Println("n append-moved bracket-events min-comparisons min-push min-pop")
		for n := 128; n <= 8192; n *= 2 {
			var s Stack[int]
			moved := 0
			for i := range n {
				oldCap := cap(s.data)
				oldLen := s.Len()
				s.Push(i)
				if cap(s.data) != oldCap {
					moved += oldLen
				}
			}
			var open Stack[byte]
			events := 0
			for range n / 2 {
				open.Push('(')
				events++
			}
			for open.Len() > 0 {
				open.Pop()
				events++
			}
			m := Constructor()
			comparisons := 0
			for i := range n {
				if m.items.Len() > 0 {
					comparisons++
				}
				m.Push(i)
			}
			for range n {
				m.Pop()
			}
			fmt.Println(n, moved, events, comparisons, n, n)
		}
	case "counts":
		fmt.Println("n brute stack-compare push pop")
		for n := 128; n <= 8192; n *= 2 {
			a := make([]int, n)
			for i := range a {
				a[i] = 58
			}
			_, c, _, _ := dailyCounts(a, false)
			_, d, p, q := dailyCounts(a, true)
			fmt.Println(n, c, d, p, q)
		}
		fmt.Println("ko'tarilish: 30..100 takror")
		for n := 128; n <= 8192; n *= 2 {
			a := make([]int, n)
			for i := range a {
				a[i] = 30 + i%71
			}
			_, c, p, q := dailyCounts(a, true)
			fmt.Println(n, c, p, q)
		}
	case "doubling":
		testing.Init()
		flag.Set("test.benchtime", "100ms")
		impl := "stack"
		if len(os.Args) > 2 {
			impl = os.Args[2]
		}
		f := dailyTemperatures
		if impl == "brute" {
			f = dailyBrute
		}
		bigo.Doubling(os.Stdout, 128, func(n int) []int {
			a := make([]int, n)
			for i := range a {
				a[i] = 58
			}
			return a
		}, func(a []int) bool { return len(f(a)) == len(a) })
	}
}
