// qoldiq: 1024 ta buyurtma (har biri aniq 64 KiB) navbatga kiradi va hammasi chiqadi; GC dan keyin qancha
// heap tirik qoladi? Rejim: slice | slice-nol | ring | chan. Har rejim alohida jarayonda ishlaydi.
// ring.go — paket ildizidagi ring.go ning aynan nusxasi (alohida main paket uni import qila olmaydi).
package main

import (
	"fmt"
	"os"
	"runtime"
)

type Order struct {
	ID      int64
	payload [64<<10 - 8]byte // jami 64 KiB
}

func heapMiB(base uint64) float64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(int64(m.HeapAlloc)-int64(base)) / (1 << 20)
}

func main() {
	const N = 1024
	mode := os.Args[1]
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	base := m.HeapAlloc
	var keep any
	length := 0
	switch mode {
	case "slice", "slice-nol":
		var q []*Order
		for i := range N {
			q = append(q, &Order{ID: int64(i)})
		}
		for len(q) > 0 {
			if mode == "slice-nol" {
				q[0] = nil
			}
			q = q[1:]
		}
		keep, length = &q, len(q)
	case "ring":
		r := NewRing[*Order](N) // ring.go: darsdagi Ring nusxasi
		for i := range N {
			r.Push(&Order{ID: int64(i)})
		}
		for r.Len() > 0 {
			r.Pop()
		}
		keep, length = &r, r.Len()
	case "chan":
		ch := make(chan *Order, N)
		for i := range N {
			ch <- &Order{ID: int64(i)}
		}
		for len(ch) > 0 {
			<-ch
		}
		keep, length = ch, len(ch)
	default:
		fmt.Fprintln(os.Stderr, "rejim: slice | slice-nol | ring | chan")
		os.Exit(2)
	}
	fmt.Printf("%-9s len=%d tirik=%.2f MiB\n", mode, length, heapMiB(base))
	runtime.KeepAlive(keep)
}
