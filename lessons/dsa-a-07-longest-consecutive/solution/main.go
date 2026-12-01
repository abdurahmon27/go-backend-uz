package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"

	"dsa/bigo"
)

// shuffledDays 0 … n-1 kunlarni aralash tartibda beradi: bitta uzun zanjir (javob n).
// Bu uchala yechim uchun eng yomon holat: hech biri erta toʻxtamaydi, brute har qadamda butun slice'ni qaraydi.
// Seed qatʼiy (DSA-A.03): bir xil n uchun har safar aynan bir xil kirish.
func shuffledDays(n int) []int {
	r := rand.New(rand.NewPCG(7, uint64(n)))
	return r.Perm(n)
}

var versions = map[string]func([]int) int{
	"brute": longestBrute,
	"sort":  longestSort,
	"set":   longestConsecutive,
}

// go run . brute 32 → n = 32 … 2048 uchun vaqt va nisbat jadvali (bigo.Doubling, DSA-A.03).
// bigo.Doubling bool qaytaradigan funksiya kutadi, shuning uchun javobni «> 0» bilan oʻraymiz:
// javob baribir hisoblanadi, b.Loop natijani saqlaydi.
func main() {
	if len(os.Args) == 3 {
		f, ok := versions[os.Args[1]]
		n0, err := strconv.Atoi(os.Args[2])
		if ok && err == nil && n0 > 0 {
			bigo.Doubling(os.Stdout, n0, shuffledDays, func(nums []int) bool { return f(nums) > 0 })
			return
		}
	}
	fmt.Fprintln(os.Stderr, "ishlatish: go run . brute|sort|set 32")
	os.Exit(2)
}
