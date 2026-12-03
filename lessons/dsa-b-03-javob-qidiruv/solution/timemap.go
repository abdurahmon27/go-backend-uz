package main

// LeetCode 981. Time Based Key-Value Store — oʻz soʻzlarimiz bilan (README): bozorning narx tarixi.
// Set(key, value, t): key mahsulot narxi t paytdan value boʻldi; t'lar qatʼiy oʻsib boradi.
// Get(key, t): t paytda amalda boʻlgan narx — vaqti t dan katta boʻlmagan eng oxirgi yozuv;
// yoʻq boʻlsa, "". Tur va metod nomlari asl masaladagidek (Constructor, Set, Get).

type entry struct {
	t     int
	value string
}

type TimeMap struct {
	history map[string][]entry // mahsulot → yozuvlar, t oʻsish tartibida
}

func Constructor() TimeMap {
	return TimeMap{history: map[string][]entry{}}
}

// Set: t'lar oʻsib kelgani uchun append slice'ni saralangan holda saqlaydi (asl masala shuni kafolatlaydi;
// tartibsiz t kelsa, Get jimgina xato javob beradi). Constructor'siz (nol qiymatli) TimeMap'da Set
// nil map'ga yozib panic beradi (GB-2.02).
func (m *TimeMap) Set(key, value string, t int) {
	m.history[key] = append(m.history[key], entry{t, value})
}

// Get: i — vaqti t dan katta birinchi yozuv. Invariant: hist[i-1].t ≤ t < hist[i].t,
// demak javob i-1 dagi yozuv; i = 0 boʻlsa, t paytda hali narx yoʻq edi.
func (m *TimeMap) Get(key string, t int) string {
	hist := m.history[key]
	i := firstTrue(len(hist), func(pos int) bool { return hist[pos].t > t })
	if i == 0 {
		return ""
	}
	return hist[i-1].value
}
