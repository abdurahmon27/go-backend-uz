package main

import (
	"dsa/bigo"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "brute":
			bigo.Doubling(os.Stdout, 256, func(n int) string { return strings.Repeat("A", n) },
				func(s string) bool { return minWindowBrute(s, "AB") != "" })
		case "window":
			bigo.Doubling(os.Stdout, 256, func(n int) string { return strings.Repeat("A", n) },
				func(s string) bool { return minWindow(s, "AB") != "" })
		case "xato":
			fmt.Println("noonvoy:", longestIf("noonvoy"), "to'g'risi:", lengthOfLongestSubstring("noonvoy"))
		case "minute":
			fmt.Println(recentErrorCounts([]int64{0, 59, 60}))
		case "errors":
			errorsReads()
		case "sanoq":
			counts()
		}
		return
	}
	fmt.Println(lengthOfLongestSubstring("nonvoy"))
	fmt.Printf("%q\n", minWindow("NXONN", "NNO"))
}

// Keng tarqalgan xato: for o'rniga if — bitta chiqarish shartni tiklamasligi mumkin.
func longestIf(s string) int {
	var count [256]int
	left, best := 0, 0
	for right := 0; right < len(s); right++ {
		count[s[right]]++
		if count[s[right]] > 1 {
			count[s[left]]--
			left++
		}
		best = max(best, right+1-left)
	}
	return best
}
