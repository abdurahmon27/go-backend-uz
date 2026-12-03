package main

import (
	"fmt"
	"slices"
)

func main() {
	x, y := 4, 9
	a := []*int{&x, &y}
	full := a
	a = slices.Delete(a, 1, 2)
	fmt.Println("len:", len(a), "eski slot nil:", full[1] == nil)
}
