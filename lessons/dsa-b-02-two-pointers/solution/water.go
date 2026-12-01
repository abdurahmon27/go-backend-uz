package main

// 🟡 IXTIYORIY — LeetCode 11. Container With Most Water: javob.
// Asl masala: https://leetcode.com/problems/container-with-most-water/

// maxArea — ikki uchdan koʻrsatkich. Yuza pastroq ustun bilan cheklanadi; pastroq ustunni
// ichkariga surmasak, u bilan har qanday ichkariroq juft torroq va undan baland emas —
// demak u ustun boshqa yaxshiroq javob bermaydi: uni tashlaymiz.
func maxArea(height []int) int {
	best := 0
	i, j := 0, len(height)-1
	for i < j {
		best = max(best, min(height[i], height[j])*(j-i))
		if height[i] < height[j] {
			i++
		} else {
			j--
		}
	}
	return best
}
