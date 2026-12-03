package main

import (
	"fmt"
	"math"
	"os"
	"runtime/debug"
	"testing"
	"time"
)

// Buyruqlar (README «Ishga tushirish»):
//
//	go run . sanoq   fib(n): oddiy rekursiya va memo — chaqiruvlar soni, bitta fib(n) vaqti, n+5 dagi nisbat
//	go run . pow     x^n: sikl (powLoop) va myPow — koʻpaytirishlar soni
//	go run . stack   powRec chuqurligi → goroutine stack'i (MemStats.StackInuse)
//	go run . sikl    powLoop(x, 2³¹−1): bitta yurish vaqti (time.Since; olchov.sh uch marta ishlatadi)
func main() {
	if len(os.Args) == 2 {
		switch os.Args[1] {
		case "sanoq":
			sanoq()
			return
		case "pow":
			powSanoq()
			return
		case "stack":
			stackJadval()
			return
		case "sikl":
			start := time.Now()
			powLoop(1.0000001, math.MaxInt32)
			fmt.Printf("powLoop(x, %d): %d koʻpaytirish, %v\n", math.MaxInt32, muls, time.Since(start).Round(time.Millisecond))
			// Taqqoslash: hisoblagichsiz oddiy sikl (muls++ har koʻpaytirishga xotira yozuvi qoʻshadi).
			start = time.Now()
			r, x := 1.0, 1.0000001
			for range math.MaxInt32 {
				r *= x
			}
			fmt.Printf("hisoblagichsiz sikl: %v (natija %.3g)\n", time.Since(start).Round(time.Millisecond), r)
			return
		}
	}
	fmt.Fprintln(os.Stderr, "ishlatish: go run . sanoq | pow | stack | sikl")
	os.Exit(2)
}

// sanoq n = 20, 25 … 40 uchun fib(n) chaqiruvlarini sanaydi va bitta chaqiruv vaqtini
// testing.Benchmark bilan oʻlchaydi (DSA-A.03 dagi bigo kabi). nisbat — oldingi qatorga (n − 5) nisbatan.
func sanoq() {
	fmt.Printf("%4s %12s %10s %7s %6s\n", "n", "chaqiruv", "ms", "nisbat", "memo")
	prev := 0.0
	for n := 20; n <= 40; n += 5 {
		calls = 0
		fib(n)
		c := calls
		calls = 0
		fibMemo(n)
		m := calls
		r := testing.Benchmark(func(b *testing.B) {
			for b.Loop() {
				fib(n)
			}
		})
		ms := float64(r.NsPerOp()) / 1e6
		if prev == 0 {
			fmt.Printf("%4d %12d %10.3f %7s %6d\n", n, c, ms, "-", m)
		} else {
			fmt.Printf("%4d %12d %10.3f %7.2f %6d\n", n, c, ms, ms/prev, m)
		}
		prev = ms
	}
}

// powSanoq ikkala usulda koʻpaytirishlarni sanaydi. x = 1.0000001, shunda natija ham chekli.
func powSanoq() {
	fmt.Printf("%12s %12s %6s\n", "n", "sikl", "myPow")
	for _, n := range []int{10, 1000, 1_000_000, 1_000_000_000, math.MaxInt32} {
		muls = 0
		powLoop(1.0000001, n)
		loop := muls
		muls = 0
		myPow(1.0000001, n)
		fmt.Printf("%12d %12d %6d\n", n, loop, muls)
	}
}

// stackJadval avval 1000 ta boʻsh goroutine'ning stack'ini, keyin powRec chuqurligi boʻyicha
// stack oʻlchamini chiqaradi. Oʻlchov paytida GC oʻchiriladi: GC stack'ni kichraytirishi mumkin.
func stackJadval() {
	debug.SetGCPercent(-1)
	fmt.Printf("yangi goroutine: %.0f bayt (1000 tasining oʻrtachasi)\n", float64(idleStacks(1000))/1000)
	fmt.Printf("%10s %10s %12s\n", "chuqurlik", "stack", "bayt/qavat")
	for _, d := range []int{10_000, 100_000, 1_000_000, 10_000_000} {
		b := stackBytes(d)
		fmt.Printf("%10d %10s %12.1f\n", d, iec(b), float64(b)/float64(d))
	}
}

// idleStacks n ta goroutine boshlaydi, hammasi kutib turgan paytda StackInuse oʻsishini qaytaradi.
func idleStacks(n int) uint64 {
	before := stackInuse()
	ready, stop := make(chan struct{}), make(chan struct{})
	for range n {
		go func() {
			ready <- struct{}{}
			<-stop
		}()
	}
	for range n {
		<-ready
	}
	grew := stackInuse() - before
	close(stop)
	return grew
}

// iec baytlarni KiB/MiB da yozadi (1 KiB = 1024 bayt).
func iec(b int64) string {
	switch {
	case b >= 1<<20:
		return fmt.Sprintf("%.0f MiB", float64(b)/(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.0f KiB", float64(b)/(1<<10))
	}
	return fmt.Sprintf("%d B", b)
}
