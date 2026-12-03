// kichraymaydi: Go map'idan hamma kalit oʻchirilsa ham uning jadvallari xotirada qoladi (go1.27.4).
// Har qatorda: GC'dan keyin heap'dagi tirik baytlar (HeapAlloc) va map'ning len'i.
package main

import (
	"fmt"
	"runtime"
)

var m map[int]int // global: kompilyator map'ni stekka qoʻymasin

func heapMB() float64 {
	runtime.GC()
	var s runtime.MemStats
	runtime.ReadMemStats(&s)
	return float64(s.HeapAlloc) / (1 << 20)
}

func main() {
	fmt.Printf("boshida:          %5.1f MiB\n", heapMB())
	m = map[int]int{}
	for i := range 1_000_000 {
		m[i] = i
	}
	fmt.Printf("1 mln kalit:      %5.1f MiB, len %d\n", heapMB(), len(m))
	for i := range 1_000_000 {
		delete(m, i)
	}
	fmt.Printf("hammasi oʻchdi:   %5.1f MiB, len %d\n", heapMB(), len(m))
	m = map[int]int{}
	fmt.Printf("yangi boʻsh map:  %5.1f MiB, len %d\n", heapMB(), len(m))
}
