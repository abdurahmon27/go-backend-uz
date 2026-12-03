package main

// Sekin, lekin toʻgʻriligi koʻrinib turadigan versiyalar (oracle, DSA-A.07): javobni birdan boshlab
// birma-bir sinaydi. Testlar va benchmark'lar ishlatadi.
//
// minEatingSpeedLinear tez versiya bilan bir xil shartni (canMove) chaqiradi: u qidiruvni tekshiradi
// (firstTrue, n, k = 0), benchmark'da esa farq faqat chaqiruvlar sonida qoladi. Kod boʻlishmaydigan
// oracle'lar tekshiruv_test.go'da: hoursSlow (boʻlishsiz soatlar), kokoSlow, shipBrute (hamma boʻlinishlar).

// minEatingSpeedLinear — k = 1, 2, 3, … birinchi yetadigani.
func minEatingSpeedLinear(piles []int, hours int) int {
	k := 1
	for !canMove(piles, hours, k) {
		k++
	}
	return k
}

// getLinear — LeetCode 981 Get'ning chiziqli versiyasi: hamma yozuvni koʻradi, vaqti t dan
// katta boʻlmaganlarning oxirgisini oladi.
func getLinear(hist []entry, t int) string {
	value := ""
	for _, e := range hist {
		if e.t <= t {
			value = e.value
		}
	}
	return value
}

// minimumTimeLinear — vazifa (LeetCode 2187) oracle'i: daqiqama-daqiqa yuradi, har daqiqada shu
// daqiqada buyurtmani tugatgan kuryerlarni sanaydi. Faqat kichik kirishlar uchun.
func minimumTimeLinear(time []int, totalTrips int) int64 {
	done := 0
	for t := 1; ; t++ {
		for _, d := range time {
			if t%d == 0 {
				done++
			}
		}
		if done >= totalTrips {
			return int64(t)
		}
	}
}
