package main

// recentErrorCounts — faqat xato logi, vaqtlar kamaymaydi, har element bitta xato.
// Har xatodan keyin oxirgi daqiqadagi xatolar soni; (now−60, now] chegarasi.
// Bu offline snapshot: kirish va chiqish slice'lari to'liq xotirada.
func recentErrorCounts(errorTimes []int64) []int {
	out := make([]int, len(errorTimes))
	left := 0
	for right, now := range errorTimes {
		for errorTimes[left] <= now-60 {
			left++
		}
		out[right] = right + 1 - left
	}
	return out
}
