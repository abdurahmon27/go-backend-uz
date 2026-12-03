// toshish: oddiy rekursiv daraja (powRec) LeetCode 50 dagi eng katta n bilan — goroutine stack'i toʻladi.
// go run ./_video/toshish          stack chegarasi: 1 GB (64 bitli tizimda boshlangʻich qiymat)
// go run ./_video/toshish kichik   debug.SetMaxStack bilan chegara 1 MiB
package main

import (
	"fmt"
	"math"
	"os"
	"runtime/debug"
)

func powRec(x float64, n int) float64 {
	if n == 0 {
		return 1
	}
	return x * powRec(x, n-1)
}

func main() {
	if len(os.Args) > 1 {
		debug.SetMaxStack(1 << 20)
	}
	defer func() {
		fmt.Println("recover:", recover())
	}()
	fmt.Println(powRec(1, math.MaxInt32))
}
