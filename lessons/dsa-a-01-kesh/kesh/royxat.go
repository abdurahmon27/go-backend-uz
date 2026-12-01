package kesh

import "math/rand/v2"

// Tugun: bog'langan ro'yxat (linked list) tuguni, 16 bayt.
type Tugun struct {
	Qiymat  int64
	Keyingi *Tugun
}

// Royxat: ro'yxat bo'ylab yurib qiymatlarni qo'shadi.
func Royxat(t *Tugun) int64 {
	var sum int64
	for ; t != nil; t = t.Keyingi {
		sum += t.Qiymat
	}
	return sum
}

// RoyxatYangi: har tugun new bilan, ketma-ket yaratiladi.
// Go allocator'i ularni odatda xotirada yonma-yon qo'yadi.
func RoyxatYangi(n int) *Tugun {
	var bosh, oxir *Tugun
	for i := range n {
		t := &Tugun{Qiymat: int64(i)}
		if bosh == nil {
			bosh = t
		} else {
			oxir.Keyingi = t
		}
		oxir = t
	}
	return bosh
}

// RoyxatSochilgan: n tugun, har biri RoyxatYangi'dagidek &Tugun{} bilan alohida yaratiladi
// (allocator ularni yonma-yon qo'yadi), lekin aralash tartibda bog'lanadi: ro'yxatdagi keyingi
// tugun xotirada uzoqda. Uzoq ishlagan dasturda qo'shish va o'chirishlardan keyin ro'yxat
// shunday bo'ladi; garbage collector tugunlarni ko'chirmaydi, ular shu joylarida qoladi.
func RoyxatSochilgan(n int, r *rand.Rand) *Tugun {
	tugunlar := make([]*Tugun, n)
	for i := range tugunlar {
		tugunlar[i] = &Tugun{}
	}
	t := Tartib(n, r)
	for k := range n {
		tugunlar[t[k]].Qiymat = int64(k)
		if k+1 < n {
			tugunlar[t[k]].Keyingi = tugunlar[t[k+1]]
		}
	}
	return tugunlar[t[0]]
}
