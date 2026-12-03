package dsa

import "fmt"

// Demo faqat videodagi kichik kirishlarni chiqaradi. Yechimlar aynan prefix.goʼdan.
func Demo(which string) string {
	switch which {
	case "303":
		a := Constructor([]int{4, -2, 6, 5, 3})
		return fmt.Sprintf("p = %v\nSumRange(1, 3) = %d\n", a.p, a.SumRange(1, 3))
	case "560":
		return fmt.Sprintf("[4 -4 4], k=4: %d\n", subarraySum([]int{4, -4, 4}, 4))
	case "mistake":
		freq := map[int]int{0: 1}
		sum, count := 0, 0
		for _, x := range []int{0, 0} {
			sum += x
			freq[sum]++
			count += freq[sum]
		}
		return fmt.Sprintf("avval yozish: %d\navval qidirish: %d\n", count, subarraySum([]int{0, 0}, 0))
	case "238":
		return fmt.Sprintf("[3 0 -2 0] -> %v\n", productExceptSelf([]int{3, 0, -2, 0}))
	case "quota":
		return fmt.Sprintf("diff = [0 7 -2 0 -7 2]\nquota = %v\n", quotaDemo())
	default:
		panic("303, 560, mistake, 238 yoki quota tanlang")
	}
}

// Namoyish uchun tayyor ishlangan bitta misol; TASK.md umumiy funksiyani talab qiladi.
func quotaDemo() []int64 {
	diff := []int64{0, 7, -2, 0, -7, 2}
	out := make([]int64, 5)
	var sum int64
	for i := range out {
		sum += diff[i]
		out[i] = sum
	}
	return out
}
