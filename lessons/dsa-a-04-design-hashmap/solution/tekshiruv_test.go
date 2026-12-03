package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"dsa/stress"
)

// Bu fayl videodagi MyHashMap'ni va TASK.md vazifasini tekshiradi. Uni oʻzgartirmang.
// Misollar, Moved/Buckets sanoqlari va amal generatori deterministik; hash seed'lari tasodifiy. Qatʼiy seed'li
// tasodifiy amallarda sekin oracle (pairMap) bilan solishtirish. Vaqt hech qayerda oʻlchanmaydi.

// --- Video: LeetCode 706 ---

func TestMasala706(t *testing.T) {
	// Bizning misol: mahsulot ID → qoldiq.
	m := Constructor()
	m.Put(1037, 7)  // olma
	m.Put(2048, 12) // non
	m.Put(1037, 5)  // olma: qoldiq yangilandi
	checks := []struct {
		key, want int
	}{{1037, 5}, {2048, 12}, {9999, -1}}
	for _, c := range checks {
		if got := m.Get(c.key); got != c.want {
			t.Errorf("Put(1037,7), Put(2048,12), Put(1037,5) dan keyin Get(%d) = %d, %d kutilgan", c.key, got, c.want)
		}
	}
	m.Remove(2048)
	if got := m.Get(2048); got != -1 {
		t.Errorf("Remove(2048) dan keyin Get(2048) = %d, -1 kutilgan", got)
	}
	m.Remove(2048) // yoʻq kalitni oʻchirish xato emas
	if got := m.Get(1037); got != 5 {
		t.Errorf("Remove(2048) dan keyin Get(1037) = %d, 5 kutilgan", got)
	}
}

// op — bitta amal: 0 Put, 1 Get, 2 Remove.
type op struct{ kind, key, val int }

// run amallarni bajarib, Get javoblarini bitta satrga yigʻadi.
func run(ops []op, put func(k, v int), get func(k int) int, remove func(k int)) string {
	var sb strings.Builder
	for _, o := range ops {
		switch o.kind {
		case 0:
			put(o.key, o.val)
		case 1:
			fmt.Fprintf(&sb, "%d ", get(o.key))
		default:
			remove(o.key)
		}
	}
	return sb.String()
}

func fastRun(ops []op) string {
	m := Constructor()
	return run(ops, m.Put, m.Get, m.Remove)
}

func oracleRun(ops []op) string {
	var p pairMap
	return run(ops, p.Put, p.Get, p.Remove)
}

// randomOps: kalitlar kichik oraliqda (0 … keys-1), shunda takror, yangilash va yoʻq kalitni oʻchirish
// tez-tez uchraydi (DSA-A.07 qoidasi). Avval koʻp Put, keyin koʻp Remove — jadval oʻsadi va (vazifada) kichrayadi.
func randomOps(keys int) func(r *rand.Rand) []op {
	return func(r *rand.Rand) []op {
		n := 1 + r.IntN(300)
		ops := make([]op, 0, 2*n)
		for range n {
			ops = append(ops, op{r.IntN(3) % 2, r.IntN(keys), r.IntN(1000)})
		}
		for range n {
			ops = append(ops, op{1 + r.IntN(2), r.IntN(keys), 0})
		}
		return ops
	}
}

func TestOracle(t *testing.T) {
	stress.Check(t, 706, 1000, randomOps(20), fastRun, oracleRun)
	stress.Check(t, 707, 1000, randomOps(500), fastRun, oracleRun)
}

// --- Video: oʻsish va hujum ---

// TestOsish: n ta har xil kalitdan keyin savatlar — n dan katta yoki teng eng kichik 8·2ᵏ (yuklama ≤ 1),
// jami koʻchirishlar Σ(8·2ᵏ+1), yaʼni n > 0 da < 2n + log₂n (amortized O(1)).
func TestOsish(t *testing.T) {
	for _, n := range []int{0, 1, 8, 9, 17, 33, 1000, 1 << 14, 100_000, 1<<20 + 1} {
		m := Constructor()
		for i, k := range randomKeys(n) {
			m.Put(k, i)
		}
		wantBuckets, wantMoved := 8, 0
		for wantBuckets < n {
			wantMoved += wantBuckets + 1
			wantBuckets *= 2
		}
		if m.Buckets() != wantBuckets {
			t.Fatalf("n = %d: savatlar %d, %d kutilgan (yozuvlar savatlardan koʻp boʻlganda ×2)", n, m.Buckets(), wantBuckets)
		}
		if m.Moved != wantMoved {
			t.Fatalf("n = %d: Moved = %d, Σ(8·2ᵏ+1) = %d kutilgan", n, m.Moved, wantMoved)
		}
	}
}

// TestHujum: 2²⁰ ga karrali kalitlar. key % len'da hammasi bitta savatga tushardi;
// seed'li hash bilan eng uzun savat qisqa boʻlishi kerak.
func TestHujum(t *testing.T) {
	m := Constructor()
	keys := attackKeys(1 << 13)
	for i, k := range keys {
		m.Put(k, i)
	}
	longest := 0
	for _, b := range m.buckets {
		longest = max(longest, len(b))
	}
	// 8192 kalit 8192 savatda: tasodifiy hash'da eng uzun savat odatda 6–8; 32 dan oshish ehtimoli
	// amalda nol (README «Tekshiruv»).
	if longest > 32 {
		t.Errorf("2²⁰ ga karrali 8192 kalit: eng uzun savat %d ta yozuv; ≤ 32 kutilgan (indeks seed'li hash bilan boʻlsin)", longest)
	}
	for i, k := range keys {
		if got := m.Get(k); got != i {
			t.Fatalf("hujum kalitlari: Get(%d) = %d, %d kutilgan", k, got, i)
		}
	}
	// Seed har jadvalda boshqa: ikki yangi jadval 64 kalitni bir xil joylashtirmasligi kerak
	// (ideal mustaqil bir tekis hash modelida mos kelish ehtimoli (1/8)⁶⁴). Qatʼiy hash'li indeks
	// (seed'siz) bu yerda yiqiladi.
	a, b := Constructor(), Constructor()
	same := true
	for k := range 64 {
		if a.index(k) != b.index(k) {
			same = false
		}
	}
	if same {
		t.Errorf("ikki yangi jadvalda 64 kalitning savatlari bir xil: indeks seed'ga bogʻliq emas (maphash.MakeSeed bilan har jadvalga yangi seed)")
	}
}

// --- TASK.md: Remove'dan keyin kichrayish ---

// TestVazifaKichrayish: 16 384 kalit yozilib, 10 tasidan boshqasi oʻchirilgach jadval kichrayishi,
// qolgan kalitlar topilishi va kichrayishdagi koʻchirishlar Moved'ga qoʻshilishi kerak.
func TestVazifaKichrayish(t *testing.T) {
	const n = 1 << 14
	keys := randomKeys(n)
	m := Constructor()
	for i, k := range keys {
		m.Put(k, i)
	}
	want, movedBefore := m.Buckets(), m.Moved
	for i, k := range keys[10:] {
		m.Remove(k)
		left := n - 1 - i
		if left < want/4 && want > 8 {
			want /= 2
		}
		if m.Buckets() != want {
			t.Fatalf("%d kalitdan %d tasi qolganda savatlar %d ta, %d kutilgan: Remove'dan keyin yozuvlar savatlarning toʻrtdan biridan kam boʻlsa (va savatlar 8 dan koʻp), savatlar ikki barobar kamayadi (TASK.md)",
				n, left, m.Buckets(), want)
		}
	}
	if d := m.Moved - movedBefore; d < 4000 || d > 2*n {
		t.Errorf("kichrayishlarda Moved %d ga oshdi; 4000 … %d kutilgan: har kichrayishda qolgan yozuvlar qayta joylanadi va sanaladi", d, 2*n)
	}
	for i, k := range keys[:10] {
		if got := m.Get(k); got != i {
			t.Errorf("kichrayishdan keyin Get(%d) = %d, %d kutilgan: yozuvlar yangi indeksiga qayta joylanmagan", k, got, i)
		}
	}
	for _, k := range keys[10:20] {
		if got := m.Get(k); got != -1 {
			t.Errorf("oʻchirilgan kalit: Get(%d) = %d, -1 kutilgan", k, got)
		}
	}
	for _, k := range keys[:10] {
		m.Remove(k)
	}
	if m.Buckets() != 8 {
		t.Errorf("hamma kalit oʻchirilgach savatlar %d ta; 8 kutilgan: jadval 8 savatdan kichraymaydi", m.Buckets())
	}
}

// TestVazifaTebranish: jadval endi oʻsgan chegarada Remove, Remove, Put, Put 1000 marta takrorlanadi.
// Kichrayish yarmida boʻlsa, har aylanishda butun jadval ikki marta koʻchadi (~2 mln koʻchirish).
// Toʻrtdan birida boʻlsa, koʻchirish yoʻq.
func TestVazifaTebranish(t *testing.T) {
	m := Constructor()
	keys := randomKeys(1025)
	for i, k := range keys {
		m.Put(k, i)
	}
	a, b := keys[0], keys[1]
	movedBefore := m.Moved
	const cycles = 1000
	for range cycles {
		m.Remove(a)
		m.Remove(b)
		m.Put(a, 1)
		m.Put(b, 2)
	}
	if d := m.Moved - movedBefore; d > 4*cycles {
		t.Errorf("chegarada %d ta amal %d ta koʻchirish qildi; ≤ %d kutilgan: kichrayish chegarasi oʻsish chegarasidan uzoq boʻlsin (TASK.md)",
			4*cycles, d, 4*cycles)
	}
	if m.Get(a) != 1 || m.Get(b) != 2 {
		t.Errorf("tebranishdan keyin Get: %d, %d; 1 va 2 kutilgan", m.Get(a), m.Get(b))
	}
}
