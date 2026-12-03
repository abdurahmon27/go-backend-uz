package main

import "slices"

// Vazifa (TASK.md): LeetCode 2187. Minimum Time to Complete Trips — oʻz soʻzlarimiz bilan:
// bozorning kuryerlari: t daqiqagacha i-kuryer ⌊t / time[i]⌋ ta buyurtma yetkazadi, hammasiniki
// qoʻshiladi. Jami kamida totalTrips boʻlishi uchun eng kam t qancha?
//
// Javob boʻyicha binary search (videodagi qolip):
//   - shart: t daqiqada kamida totalTrips buyurtma yetkaziladimi? t oʻssa, yetkazilgan kamaymaydi:
//     false … false true … true;
//   - n: eng tez kuryer yolgʻiz oʻzi n = min(time) × totalTrips daqiqada ulguradi → f(n) haqiqatan rost
//     (asl masalada n ≤ 10⁷ × 10⁷ = 10¹⁴, int'ga sigʻadi);
//   - t = 0 da hech kim hech narsa yetkazmagan: shart false, boʻlish ham xavfsiz (time[i] ≥ 1).
func minimumTime(time []int, totalTrips int) int64 {
	n := slices.Min(time) * totalTrips
	return int64(firstTrue(n, func(t int) bool {
		done := 0
		for _, d := range time {
			done += t / d
			if done >= totalTrips {
				return true // yetarli: qolgan kuryerlarni sanash shart emas
			}
		}
		return false
	}))
}
