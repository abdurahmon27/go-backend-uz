package main

// Event — bitta kuzatilgan bozor so'rovi. At: kuzatuv boshidan o'tgan butun soniya,
// Failed: so'rov xato bilan tugaganmi. At ≥ 0, tartib kamaymaydi.
type Event struct {
	At     int64
	Failed bool
}

// countErrors har i uchun (at(i).At−60, at(i).At] oralig'idagi, hozirgacha
// ko'rilgan (0…i) xatolar sonini qaytaradi. at bir xil indeksga bir xil Event beradi.
// STARTER: javob to'g'ri, lekin qayta skanerlaydi. TASK.md: ≤ 3*n o'qishga o'tkazing.
func countErrors(n int, at func(int) Event) []int {
	out := make([]int, n)
	for right := 0; right < n; right++ {
		now := at(right).At
		for j := 0; j <= right; j++ {
			e := at(j)
			if e.At > now-60 && e.Failed {
				out[right]++
			}
		}
	}
	return out
}
