package main

import (
	"dsa/bigo"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
)

// randomNums — LeetCode 239 oraligʻida (−10⁴ … 10⁴) qatʼiy seed'li sonlar.
func randomNums(n int) []int {
	r := rand.New(rand.NewPCG(239, uint64(n)))
	a := make([]int, n)
	for i := range a {
		a[i] = r.IntN(20001) - 10000
	}
	return a
}

func main() {
	mode := "demo"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	switch mode {
	case "demo":
		q := Constructor(3)
		fmt.Println(q.Front(), q.IsEmpty())
		fmt.Println(q.EnQueue(900), q.EnQueue(600), q.EnQueue(800), q.EnQueue(700))
		fmt.Println(q.DeQueue(), q.DeQueue(), q.EnQueue(1000), q.EnQueue(950))
		fmt.Println(q.Front(), q.Rear(), q.IsFull())
		fmt.Println("oyna:", maxSlidingWindow([]int{900, 600, 800, 700, 650, 950}, 3))
	case "xato":
		r := RingMod[int]{buf: make([]int, 3)}
		r.Push(900)
		r.Push(600)
		r.Push(800)
		r.Pop()
		r.Push(1000)
		fmt.Println("head:", r.head, "n:", r.n)
		fmt.Println("Back:", r.badBack())
	case "counts":
		n := 1 << 16
		nums := randomNums(n)
		fmt.Println("n k brute deque-cmp push pop")
		for k := 16; k <= 1024; k *= 2 {
			_, b := bruteCounts(nums, k)
			_, c, p, q := dequeCounts(nums, k)
			fmt.Println(n, k, b, c, p, q)
		}
	case "doubling":
		testing.Init()
		flag.Set("test.benchtime", "100ms")
		impl := "deque"
		if len(os.Args) > 2 {
			impl = os.Args[2]
		}
		f := maxSlidingWindow
		if impl == "brute" {
			f = maxBrute
		}
		// k = n/4: brute ≈ (3n/4)·(n/4) solishtirish, deque < 2n.
		bigo.Doubling(os.Stdout, 1024, randomNums, func(a []int) bool {
			return len(f(a, len(a)/4)) == len(a)-len(a)/4+1
		})
	default:
		fmt.Fprintln(os.Stderr, "rejim: demo | xato | counts | doubling [brute|deque]")
		os.Exit(2)
	}
}
