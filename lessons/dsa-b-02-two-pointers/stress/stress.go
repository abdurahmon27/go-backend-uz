// Package stress tez yechimni sekin, lekin toʻgʻri yechim (oracle) bilan qatʼiy seed'li tasodifiy
// kirishlarda solishtiradi (stress test). DSA-A.07 da yozilgan; keyingi DSA darslari bu papkani
// oʻz papkasiga koʻchiradi (har dars papkasi mustaqil).
//
// Qoidalar (DSA-A.07):
//   - oracle tez yechim bilan kod boʻlishmasin: umumiy xato boʻlsa, ikkalasi bir xil notoʻgʻri javob beradi;
//   - qiymatlar oraligʻini kichik oling (masalan 0 … 10): takror va qoʻshni qiymatlar tez-tez chiqadi,
//     chekka holatlar shunda uchraydi;
//   - seed qatʼiy: yiqilgan urinish ertaga ham aynan shu kirish bilan yiqiladi.
package stress

import (
	"math/rand/v2"
	"testing"
)

// Check gen bilan runs ta tasodifiy kirish yasaydi va har birida fast va oracle javobini solishtiradi.
// Birinchi farqda test toʻxtaydi; xabarda seed, urinish raqami va kirish bor.
// Eslatma: fast kirishni oʻzgartirsa (masalan, joyida saralasa), oracle oʻzgargan kirishni oladi va
// xabarda ham oʻzgargan kirish chiqadi; slice'ni oʻzgartiradigan yechimni slices.Clone bilan oʻrang.
func Check[In any, Out comparable](t *testing.T, seed uint64, runs int,
	gen func(*rand.Rand) In, fast, oracle func(In) Out) {
	t.Helper()
	r := rand.New(rand.NewPCG(seed, seed))
	for i := range runs {
		in := gen(r)
		if got, want := fast(in), oracle(in); got != want {
			t.Fatalf("seed %d, %d-urinish: kirish %v: javob %v, oracle %v", seed, i+1, in, got, want)
		}
	}
}

// Ints n ta butun son qaytaradi, har biri lo … hi oraligʻida (ikkalasi ham kiradi).
func Ints(r *rand.Rand, n, lo, hi int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = lo + r.IntN(hi-lo+1)
	}
	return s
}
