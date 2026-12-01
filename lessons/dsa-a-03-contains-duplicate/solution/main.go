package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"

	"dsa/bigo"
)

// distinctIDs n ta har xil ID beradi (0 … n-1, aralash tartibda): takror yoʻq,
// shuning uchun har yechim oxirigacha ishlaydi — eng yomon holat.
// Seed qatʼiy: bir xil n uchun har ishga tushirishda aynan bir xil kirish.
func distinctIDs(n int) []int {
	r := rand.New(rand.NewPCG(1, uint64(n)))
	return r.Perm(n)
}

var versions = map[string]func([]int) bool{
	"brute": containsDuplicateBrute,
	"sort":  containsDuplicateSort,
	"map":   containsDuplicate,
}

// go run . brute 1024 → n = 1024 … 65536 uchun vaqt va nisbat jadvali.
func main() {
	if len(os.Args) == 3 {
		f, ok := versions[os.Args[1]]
		n0, err := strconv.Atoi(os.Args[2])
		if ok && err == nil && n0 > 0 {
			bigo.Doubling(os.Stdout, n0, distinctIDs, f)
			return
		}
	}
	fmt.Fprintln(os.Stderr, "ishlatish: go run . brute|sort|map 1024")
	os.Exit(2)
}
