package main

// LeetCode 3: https://leetcode.com/problems/longest-substring-without-repeating-characters/
// ASCII shartida byte = bitta belgi. UTF-8 harflari uchun bu imzo yetarli shart emas.
func lengthOfLongestSubstring(s string) int {
	var count [256]int
	left, best := 0, 0
	for right := 0; right < len(s); right++ {
		count[s[right]]++
		for count[s[right]] > 1 {
			count[s[left]]--
			left++
		}
		best = max(best, right+1-left)
	}
	return best
}

// LeetCode 76: https://leetcode.com/problems/minimum-window-substring/
// deficit[c] = t ichidagi c soni − joriy oynadagi c soni; manfiy = ortiqcha.
func minWindow(s string, t string) string {
	if len(t) == 0 {
		return ""
	}
	var deficit [256]int
	for i := 0; i < len(t); i++ {
		deficit[t[i]]++
	}
	left, missing := 0, len(t)
	start, best := 0, len(s)+1
	for right := 0; right < len(s); right++ {
		if deficit[s[right]] > 0 {
			missing--
		}
		deficit[s[right]]--
		for missing == 0 {
			if right+1-left < best {
				start, best = left, right+1-left
			}
			deficit[s[left]]++
			if deficit[s[left]] > 0 {
				missing++
			}
			left++
		}
	}
	if best > len(s) {
		return ""
	}
	return s[start : start+best]
}
