// Videodagi xato (sahna "xato-*"): kirish tasodifiy, lekin takrorli.
// go run ./_video/takror map 1024
package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"

	"dsa/bigo"
)

// randomIDs n ta tasodifiy ID beradi, har biri 0 … 999 999 oraligʻida.
// Takror boʻlmasa kerakdek tuyuladi, lekin n ≈ 1200 dayoq bir xil ID chiqishi kutiladi
// (tugʻilgan kun paradoksi), va brute hamda map yechimlari oʻsha joyda toʻxtaydi.
func randomIDs(n int) []int {
	r := rand.New(rand.NewPCG(1, uint64(n)))
	ids := make([]int, n)
	for i := range ids {
		ids[i] = r.IntN(1_000_000)
	}
	return ids
}

var versions = map[string]func([]int) bool{
	"brute": containsDuplicateBrute,
	"sort":  containsDuplicateSort,
	"map":   containsDuplicate,
}

func main() {
	if len(os.Args) == 3 {
		f, ok := versions[os.Args[1]]
		n0, err := strconv.Atoi(os.Args[2])
		if ok && err == nil && n0 > 0 {
			bigo.Doubling(os.Stdout, n0, randomIDs, f)
			return
		}
	}
	fmt.Fprintln(os.Stderr, "ishlatish: go run ./_video/takror brute|sort|map 1024")
	os.Exit(2)
}
