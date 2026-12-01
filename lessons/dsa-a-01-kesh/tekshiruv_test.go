package dsa

// Vazifani tekshiradi (TASK.md). Oʻzgartirmang.
//
// Tekshiruv vaqtni oʻlchamaydi: faqat natija toʻgʻriligini. Har natija uchun xossa tekshiriladi:
// m×n jadvaldan n×m jadval chiqadi va har i, j uchun t[j][i] == m[i][j]. Misollar + tasodifiy
// jadvallar (qayd etilgan seed: har ishga tushirishda bir xil jadvallar, DSA-A.03).

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// misollar: bizning savdo jadvallarimiz (qator = mahsulot, ustun = kun, qiymat = sotilgan dona).
var misollar = []struct {
	nom     string
	m, kutu [][]int
}{
	{"2 mahsulot × 3 kun", [][]int{{5, 0, 2}, {1, 4, 0}}, [][]int{{5, 1}, {0, 4}, {2, 0}}},
	{"3 mahsulot × 3 kun", [][]int{{12, 0, 7}, {3, 9, 1}, {4, 4, 8}}, [][]int{{12, 3, 4}, {0, 9, 4}, {7, 1, 8}}},
	{"1 mahsulot × 4 kun", [][]int{{7, 8, 9, 10}}, [][]int{{7}, {8}, {9}, {10}}},
	{"4 mahsulot × 1 kun", [][]int{{7}, {8}, {9}, {10}}, [][]int{{7, 8, 9, 10}}},
	{"1×1", [][]int{{-3}}, [][]int{{-3}}},
	{"manfiy va katta qiymatlar", [][]int{{-1_000_000_000, 1_000_000_000}, {0, -1}}, [][]int{{-1_000_000_000, 0}, {1_000_000_000, -1}}},
}

// chaqir: f'ni chaqiradi; panic boʻlsa, uni matn qilib qaytaradi (test yiqilmasdan xabar beramiz).
func chaqir(f func() [][]int) (natija [][]int, panicMatni string) {
	defer func() {
		if r := recover(); r != nil {
			panicMatni = fmt.Sprint(r)
		}
	}()
	return f(), ""
}

// xossa: t m'ning transpose'imi? Boʻlsa "", boʻlmasa nima notoʻgʻriligi.
func xossa(m, t [][]int) string {
	rows, cols := len(m), len(m[0])
	if len(t) != cols {
		return fmt.Sprintf("natijada %d qator, %d×%d jadvaldan %d×%d chiqishi kerak (qatorlar soni = ustunlar soni)", len(t), rows, cols, cols, rows)
	}
	for j := range t {
		if len(t[j]) != rows {
			return fmt.Sprintf("natijaning %d-qatorida %d element, %d boʻlishi kerak", j, len(t[j]), rows)
		}
	}
	for i := range rows {
		for j := range cols {
			if t[j][i] != m[i][j] {
				return fmt.Sprintf("t[%d][%d] = %d, m[%d][%d] = %d boʻlishi kerak", j, i, t[j][i], i, j, m[i][j])
			}
		}
	}
	return ""
}

// kor: kichik jadvalni toʻliq, kattasini faqat oʻlchami bilan koʻrsatadi (xabar qisqa boʻlsin).
func kor(m [][]int) string {
	if len(m) == 0 || len(m)*len(m[0]) <= 16 {
		return fmt.Sprint(m)
	}
	return fmt.Sprintf("%d×%d jadval", len(m), len(m[0]))
}

func nusxala(m [][]int) [][]int {
	c := make([][]int, len(m))
	for i := range m {
		c[i] = slices.Clone(m[i])
	}
	return c
}

func tasodifiy(r *rand.Rand) [][]int {
	rows, cols := 1+r.IntN(40), 1+r.IntN(40)
	m := make([][]int, rows)
	for i := range m {
		m[i] = make([]int, cols)
		for j := range m[i] {
			m[i][j] = r.IntN(2001) - 1000
		}
	}
	return m
}

// tekshir: bitta jadval uchun f'ning natijasini hamma tomondan tekshiradi.
func tekshir(t *testing.T, nom string, m [][]int, f func([][]int) [][]int) {
	t.Helper()
	asl := nusxala(m)
	got, p := chaqir(func() [][]int { return f(m) })
	switch {
	case p != "":
		t.Fatalf("%s: %s uchun panic: %s.\n\tIndeks chegaradan chiqdimi? Natija jadvali n×m: m×n emas (TASK.md, 1-maslahat)", nom, kor(asl), p)
	case got == nil:
		t.Fatalf("%s: %s uchun nil qaytdi, %s kutilgan. Funksiya hali yozilmagan (TASK.md)", nom, kor(asl), kor(xossaKutu(asl)))
	}
	if x := xossa(asl, got); x != "" {
		t.Fatalf("%s: %s uchun %s qaytdi, %s kutilgan: %s", nom, kor(asl), kor(got), kor(xossaKutu(asl)), x)
	}
	for i := range m {
		if !slices.Equal(m[i], asl[i]) {
			t.Fatalf("%s: kiruvchi jadval oʻzgardi: %s edi, %s boʻldi. Natijani yangi jadvalga yozing", nom, kor(asl), kor(m))
		}
	}
	// Natija kiruvchi jadval bilan xotirani boʻlishmasligi kerak: natijaning har katagini
	// oʻzgartirib, kiruvchi jadvalni toʻliq qayta solishtiramiz.
	for j := range got {
		for i := range got[j] {
			got[j][i] = -got[j][i] - 1
		}
	}
	for i := range m {
		if !slices.Equal(m[i], asl[i]) {
			t.Fatalf("%s: natijani oʻzgartirsak, kiruvchi jadval ham oʻzgaradi: natija uning qatorlari xotirasini ishlatyapti. make bilan yangi qatorlar yarating", nom)
		}
	}
}

// xossaKutu: kutilgan javob, faqat xato xabarida koʻrsatish uchun.
func xossaKutu(m [][]int) [][]int {
	k := make([][]int, len(m[0]))
	for j := range k {
		k[j] = make([]int, len(m))
		for i := range m {
			k[j][i] = m[i][j]
		}
	}
	return k
}

func TestVazifaTranspose(t *testing.T) {
	for _, c := range misollar {
		tekshir(t, c.nom, c.m, transpose)
		if got, _ := chaqir(func() [][]int { return transpose(nusxala(c.m)) }); !teng(got, c.kutu) {
			t.Fatalf("%s: %v kutilgan, %v qaytdi", c.nom, c.kutu, got)
		}
	}
	r := rand.New(rand.NewPCG(867, 1))
	for k := range 500 {
		tekshir(t, fmt.Sprintf("tasodifiy jadval #%d", k), tasodifiy(r), transpose)
	}
}

func TestVazifaBlok(t *testing.T) {
	// Faqat boʻsh qoliq (nil qaytaradi, panic yoʻq) SKIP; panic — xato.
	if got, p := chaqir(func() [][]int { return transposeBlok([][]int{{1, 2}}, 1) }); got == nil && p == "" {
		t.Skip("ixtiyoriy: transposeBlok yozilmagan (TASK.md 2)")
	}
	r := rand.New(rand.NewPCG(867, 2))
	for k := range 300 {
		m := tasodifiy(r)
		for _, b := range []int{1, 2, 3, 8, 64} {
			tekshir(t, fmt.Sprintf("transposeBlok, b = %d, tasodifiy jadval #%d", b, k), m, func(m [][]int) [][]int { return transposeBlok(m, b) })
		}
	}
}

func teng(a, b [][]int) bool {
	return slices.EqualFunc(a, b, func(x, y []int) bool { return slices.Equal(x, y) })
}
