// sarlavha: 1024 ta buyurtmani q = q[1:] bilan olgandan keyin slice sarlavhasi qayerga ishora qiladi?
package main

import (
	"fmt"
	"unsafe"
)

type Order struct {
	ID      int64
	payload [64<<10 - 8]byte
}

func main() {
	var q []*Order
	for i := range 1024 {
		q = append(q, &Order{ID: int64(i)})
	}
	base := unsafe.SliceData(q)
	c := cap(q)
	for len(q) > 0 {
		q = q[1:]
	}
	fmt.Println("array slots", c, "bytes", c*8, "len", len(q), "cap", cap(q), "offset slots", (uintptr(unsafe.Pointer(unsafe.SliceData(q)))-uintptr(unsafe.Pointer(base)))/8)
}
