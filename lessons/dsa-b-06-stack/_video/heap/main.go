package main

import (
	"fmt"
	"os"
	"runtime"
)

type Stack[T any] struct{ data []T }

func (s *Stack[T]) Push(x T) { s.data = append(s.data, x) }
func (s *Stack[T]) Pop(clearSlot bool) {
	i := len(s.data) - 1
	if clearSlot {
		var zero T
		s.data[i] = zero
	}
	s.data = s.data[:i]
}
func heap() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}
func main() {
	clearSlot := len(os.Args) > 1 && os.Args[1] == "clear"
	base := heap()
	s := Stack[*[1 << 20]byte]{data: make([]*[1 << 20]byte, 0, 64)}
	for i := range 64 {
		x := new([1 << 20]byte)
		x[0] = byte(i)
		s.Push(x)
	}
	full := heap()
	for len(s.data) > 0 {
		s.Pop(clearSlot)
	}
	after := heap()
	runtime.KeepAlive(s)
	fmt.Printf("HeapAlloc delta MiB: full=%.2f after=%.2f len=%d cap=%d clear=%v\n", float64(full-base)/(1<<20), float64(after-base)/(1<<20), len(s.data), cap(s.data), clearSlot)
}
