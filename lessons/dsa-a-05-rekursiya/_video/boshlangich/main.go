// boshlangich: GC chuqur stack'ni koʻrsa, yangi goroutine'lar kattaroq stack bilan boshlanadi
// (runtime/stack.go gcComputeStartingStackSize, GODEBUG=adaptivestackstart=1 — boshlangʻich qiymat).
// README «Chuqurroq: boshlangʻich stack doim 2 KiB emas».
package main

import (
	"fmt"
	"runtime"
	"runtime/metrics"
)

// deep d qavat pastga tushadi va eng pastda GC'ni chaqiradi: GC shu chuqur stack'ni koʻradi.
func deep(d int) int {
	if d == 0 {
		runtime.GC()
		return 0
	}
	return deep(d-1) + 1
}

func startingSize() uint64 {
	s := []metrics.Sample{{Name: "/gc/stack/starting-size:bytes"}}
	metrics.Read(s)
	return s[0].Value.Uint64()
}

// perGoroutine 100 ta yangi, kutib turgan goroutine boshlanganda StackInuse oʻrtacha qanchaga oshadi.
// Tugagan goroutine'lar stack'i bilan qayta ishlatilishi mumkin, shuning uchun bu taxminiy oʻlchov.
func perGoroutine() int64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	before := m.StackInuse
	ready, stop := make(chan bool), make(chan bool)
	for range 100 {
		go func() { ready <- true; <-stop }()
	}
	for range 100 {
		<-ready
	}
	runtime.ReadMemStats(&m)
	close(stop)
	return (int64(m.StackInuse) - int64(before)) / 100
}

func main() {
	fmt.Printf("boshida:                 starting-size %8d bayt, yangi goroutine ~%d bayt\n", startingSize(), perGoroutine())
	done := make(chan bool)
	go func() { deep(1_000_000); done <- true }()
	<-done
	fmt.Printf("GC chuqur stack koʻrdi:  starting-size %8d bayt, yangi goroutine ~%d bayt\n", startingSize(), perGoroutine())
	runtime.GC()
	fmt.Printf("yana bitta GC'dan keyin: starting-size %8d bayt\n", startingSize())
}
