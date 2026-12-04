package main

import (
	"container/list"
	"dsa/bigo"
	"flag"
	"fmt"
	"math/rand/v2"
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
		head, _ := fromSlice([]int{100, 200, 300}, -1)
		fmt.Println(values(head, 10), "→", values(reverseList(head), 10))
		vals := []int{10, 20, 30, 40, 50}
		c, _ := fromSlice(vals, 2)
		m := meet(c)
		fmt.Println(show(vals, 2), "halqa:", hasCycle(c), "uchrashuv:", m.Val, "boshi:", detectCycle(c).Val)
	case "xato":
		head, _ := fromSlice([]int{100, 200, 300}, -1)
		fmt.Println(values(head, 10), "→", values(badReverse(head), 10))
	case "qadam":
		// Har n uchun 1000 ta tasodifiy halqali roʻyxat (μ va λ tasodifiy): eng koʻp pointer siljishi / n.
		r := rand.New(rand.NewPCG(142, 142))
		fmt.Println("n eng-kop-siljish siljish/n")
		for n := 1250; n <= 10000; n *= 2 {
			worst := 0
			for range 1000 {
				pos := r.IntN(n)
				head, nodes := fromSlice(make([]int, n), pos)
				k1, k2, s := floydCounts(head)
				if s != nodes[pos] {
					panic("floydCounts: notoʻgʻri boshi")
				}
				worst = max(worst, 3*k1+2*k2)
			}
			fmt.Printf("%d %d %.2f\n", n, worst, float64(worst)/float64(n))
		}
	case "stdlib":
		var l list.List // nol qiymat: Init chaqirilmagan
		e := l.PushBack(100)
		l.PushBack(200)
		fmt.Println("nol qiymat:", l.Len(), l.Front().Value)
		var other list.List
		other.Remove(e) // e boshqa roʻyxatniki: e.list != &other
		fmt.Println("begona Remove:", l.Len(), other.Len())
		l.Remove(e)
		fmt.Println("Remove'dan keyin:", l.Len(), e.Next())
	case "doubling":
		testing.Init()
		if err := flag.Set("test.benchtime", "100ms"); err != nil {
			panic(err)
		}
		impl := "reverse"
		if len(os.Args) > 2 {
			impl = os.Args[2]
		}
		// holder: reverseList yangi boshni qaytaradi; keyingi chaqiruv shu boshdan boshlaydi
		// (roʻyxat har chaqiruvda teskari boʻladi, har biri n qadam).
		type holder struct{ head *ListNode }
		gen := func(n int) *holder { return &holder{buildInOrder(n)} }
		if impl == "floyd" {
			gen = func(n int) *holder { h, _ := fromSlice(make([]int, n), n/2); return &holder{h} }
		}
		bigo.Doubling(os.Stdout, 1024, gen, func(x *holder) bool {
			if impl == "floyd" {
				return detectCycle(x.head) != nil
			}
			x.head = reverseList(x.head)
			return x.head != nil
		})
	default:
		fmt.Fprintln(os.Stderr, "rejim: demo | xato | qadam | stdlib | doubling [reverse|floyd]")
		os.Exit(2)
	}
}
