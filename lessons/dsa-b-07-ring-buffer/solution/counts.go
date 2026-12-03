package main

// Sanoq nusxalari: qiymat solishtirishlarini sanaydi. Testlar natijani asl funksiyalar bilan solishtiradi.
func bruteCounts(nums []int, k int) ([]int, int) {
	out := make([]int, 0, len(nums)-k+1)
	cmp := 0
	for i := k - 1; i < len(nums); i++ {
		m := nums[i]
		for j := i - k + 1; j < i; j++ {
			cmp++
			m = max(m, nums[j])
		}
		out = append(out, m)
	}
	return out, cmp
}

func dequeCounts(nums []int, k int) (out []int, cmp, push, pop int) {
	out = make([]int, 0, len(nums)-k+1)
	dq := make([]int, 0, len(nums))
	head := 0
	for i, x := range nums {
		if head < len(dq) && dq[head] <= i-k {
			head++
			pop++
		}
		for len(dq) > head {
			cmp++
			if nums[dq[len(dq)-1]] > x {
				break
			}
			dq = dq[:len(dq)-1]
			pop++
		}
		dq = append(dq, i)
		push++
		if i >= k-1 {
			out = append(out, nums[dq[head]])
		}
	}
	return out, cmp, push, pop
}
