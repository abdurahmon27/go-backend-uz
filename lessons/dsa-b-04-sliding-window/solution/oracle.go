package main

// Mustaqil oracle: har chap indeksdan qayta boshlaydi, birinchi qoplaydigan o'nggacha.
// need va have alohida: tez yechimning deficit kodini bo'lishmaydi.
func minWindowBrute(s, t string) string {
	if len(t) == 0 {
		return ""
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
	if best > len(s) {
		return ""
	}
	return s[start : start+best]
}

func longestBrute(s string) int {
	best := 0
	for left := 0; left < len(s); left++ {
		var seen [256]bool
		for right := left; right < len(s); right++ {
			if seen[s[right]] {
				break
			}
			seen[s[right]] = true
			best = max(best, right+1-left)
		}
	}
	return best
}
