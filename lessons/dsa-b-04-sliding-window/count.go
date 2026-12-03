package main

import (
	"fmt"
	"strings"
)

// Vaqt o'rniga o'qish/endpoint/target qadamlarini deterministik sanash.
func windowSteps(s, t string) (target, add, remove int) {
	if t == "" {
		return
	}
	var d [256]int
	for i := 0; i < len(t); i++ {
		d[t[i]]++
		target++
	}
	left, missing := 0, len(t)
	for right := 0; right < len(s); right++ {
		if d[s[right]] > 0 {
			missing--
		}
		d[s[right]]--
		add++
		for missing == 0 {
			d[s[left]]++
			if d[s[left]] > 0 {
				missing++
			}
			left++
			remove++
		}
	}
	return
}
func longestSteps(s string) (add, remove int) {
	var c [256]int
	left := 0
	for right := 0; right < len(s); right++ {
		c[s[right]]++
		add++
		for c[s[right]] > 1 {
			c[s[left]]--
			left++
			remove++
		}
	}
	return
}
func counts() {
	fmt.Println("n brute-qadam LC3-qadam LC76-qadam target-qadam")
	for n := 256; n <= 16384; n *= 2 {
		a, b := longestSteps(strings.Repeat("a", n))
		target, add, remove := windowSteps(strings.Repeat("A", n), strings.Repeat("A", n))
		_, steps := bruteSteps(strings.Repeat("A", n), "AB")
		fmt.Println(n, steps, a+b, add+remove, target)
	}
}

// Oracle nusxasiga faqat steps++ qo'shilgan; haqiqiy bajarilgan iteratsiyalar sanaladi.
func bruteSteps(s, t string) (answer string, steps int) {
	if t == "" {
		return
	}
	var need [256]int
	for i := 0; i < len(t); i++ {
		need[t[i]]++
	}
	start, best := 0, len(s)+1
	for left := 0; left < len(s); left++ {
		var have [256]int
		missing := len(t)
		for right := left; right < len(s); right++ {
			steps++
			c := s[right]
			have[c]++
			if have[c] <= need[c] {
				missing--
			}
			if missing == 0 {
				if right+1-left < best {
					start, best = left, right+1-left
				}
				break
			}
		}
	}
	if best <= len(s) {
		answer = s[start : start+best]
	}
	return
}
func errorsReads() {
	fmt.Println("n hodisa-oqish")
	for n := 256; n <= 16384; n *= 2 {
		reads := 0
		countErrors(n, func(i int) Event { reads++; return Event{int64(i), true} })
		fmt.Println(n, reads)
	}
}
