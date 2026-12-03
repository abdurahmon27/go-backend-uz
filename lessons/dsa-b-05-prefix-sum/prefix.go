// Package dsa immutable oraliq hisoblari va batch kvota oʻzgarishlari.
package dsa

// NumArray LeetCode 303: p[i] — nums[:i] yigʻindisi.
type NumArray struct{ p []int }

func Constructor(nums []int) NumArray {
	p := make([]int, len(nums)+1)
	for i, x := range nums {
		p[i+1] = p[i] + x
	}
	return NumArray{p: p}
}

// SumRange ikki chegara ham kiradigan [left, right] yigʻindisi.
// Shart: 0 <= left <= right < boshlangʻich nums uzunligi.
func (a *NumArray) SumRange(left int, right int) int {
	return a.p[right+1] - a.p[left]
}

func sumBrute(nums []int, left, right int) int {
	sum := 0
	for i := left; i <= right; i++ {
		sum += nums[i]
	}
	return sum
}

// subarraySum LeetCode 560: boʻsh boʻlmagan, ketma-ket oraliqlar soni.
func subarraySum(nums []int, k int) int {
	freq := map[int]int{0: 1}
	sum, count := 0, 0
	for _, x := range nums {
		sum += x
		count += freq[sum-k]
		freq[sum]++
	}
	return count
}

func subarrayBrute(nums []int, k int) int {
	count := 0
	for left := range nums {
		sum := 0
		for right := left; right < len(nums); right++ {
			sum += nums[right]
			if sum == k {
				count++
			}
		}
	}
	return count
}

// productExceptSelf LeetCode 238: boʻlishsiz, natija sliceʼi va ikki skalyar.
func productExceptSelf(nums []int) []int {
	out := make([]int, len(nums))
	left := 1
	for i, x := range nums {
		out[i] = left
		left *= x
	}
	right := 1
	for i := len(nums) - 1; i >= 0; i-- {
		out[i] *= right
		right *= nums[i]
	}
	return out
}

func productBrute(nums []int) []int {
	out := make([]int, len(nums))
	for i := range nums {
		out[i] = 1
		for j, x := range nums {
			if i != j {
				out[i] *= x
			}
		}
	}
	return out
}

// RevenuePrefix bozor tushumi: int64, tiyin; kunlar oldindan tartiblangan.
func RevenuePrefix(days []int64) []int64 {
	p := make([]int64, len(days)+1)
	for i, x := range days {
		p[i+1] = p[i] + x
	}
	return p
}

// RangeBatch q ta soʻrovni prefix qurilishini ham qoʻshib bajaradi.
func RangeBatch(nums []int, queries [][2]int, prefix bool) int {
	total := 0
	if prefix {
		a := Constructor(nums)
		for _, q := range queries {
			total += a.SumRange(q[0], q[1])
		}
	} else {
		for _, q := range queries {
			total += sumBrute(nums, q[0], q[1])
		}
	}
	return total
}
