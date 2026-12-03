// append har safar joy tugaganda cap qanday oʻsishini koʻrsatadi (go1.27.4, []int64).
// Har qator: append'dan keyingi len, yangi cap va shu append koʻchirgan elementlar (eski len).
// Oxirida: jami koʻchirishlar va ularning n ga nisbati.
package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	n := 3000
	if len(os.Args) == 2 {
		n, _ = strconv.Atoi(os.Args[1])
	}
	var s []int64
	copied := 0
	fmt.Printf("%8s %8s %9s\n", "len", "cap", "koʻchdi")
	for i := range n {
		if len(s) == cap(s) {
			copied += len(s)
			s = append(s, int64(i))
			fmt.Printf("%8d %8d %9d\n", len(s), cap(s), len(s)-1)
			continue
		}
		s = append(s, int64(i))
	}
	fmt.Printf("jami koʻchdi %d, n %d, nisbat %.2f\n", copied, n, float64(copied)/float64(n))
}
