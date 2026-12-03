package dsa

// Update Left va Right kunlarida ham amal qiladi. Delta manfiy ham boʻlishi mumkin.
type Update struct {
	Left, Right int
	Delta       int64
}

// ApplyQuota har update uchun ikki chegara, keyin bitta prefix scan.
func ApplyQuota(n int, updates []Update) []int64 {
	diff := make([]int64, n+1)
	for _, u := range updates {
		diff[u.Left] += u.Delta
		diff[u.Right+1] -= u.Delta
	}
	out := make([]int64, n)
	var sum int64
	for i := range out {
		sum += diff[i]
		out[i] = sum
	}
	return out
}

// FirstOverQuota faqat barcha yangilashlardan KEYINGI kvotani tekshiradi.
func FirstOverQuota(n int, updates []Update, limit int64) int {
	for day, quota := range ApplyQuota(n, updates) {
		if quota > limit {
			return day
		}
	}
	return -1
}
