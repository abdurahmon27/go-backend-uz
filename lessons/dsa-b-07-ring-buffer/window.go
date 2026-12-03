package main

// maxBrute — sekin, lekin toʻgʻri oracle: har oynani boshidan koʻradi, O(n·k).
func maxBrute(nums []int, k int) []int {
	out := make([]int, 0, len(nums)-k+1)
	for i := k - 1; i < len(nums); i++ {
		m := nums[i]
		for j := i - k + 1; j < i; j++ {
			m = max(m, nums[j])
		}
		out = append(out, m)
	}
	return out
}

// maxSlidingWindow — LeetCode 239, monotonic deque: dq[head:] indekslar, qiymatlari kamayib boradi.
// Har indeks bir marta kiradi va koʻpi bilan bir marta chiqadi: O(n).
func maxSlidingWindow(nums []int, k int) []int {
	out := make([]int, 0, len(nums)-k+1)
	dq := make([]int, 0, len(nums))
	head := 0
	for i, x := range nums {
		if head < len(dq) && dq[head] <= i-k {
			head++ // oynadan chiqqan indeks: oldidan
		}
		for len(dq) > head && nums[dq[len(dq)-1]] <= x {
			dq = dq[:len(dq)-1] // x dan katta boʻlmagani: orqadan
		}
		dq = append(dq, i)
		if i >= k-1 {
			out = append(out, nums[dq[head]])
		}
	}
	return out
}
