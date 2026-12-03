package main

// muls — koʻpaytirishlar soni. Har koʻpaytirish mul orqali oʻtadi, shuning uchun sanoq aniq.
var muls int

func mul(a, b float64) float64 {
	muls++
	return a * b
}

// powLoop — x ni n marta koʻpaytirish: O(n) koʻpaytirish. e int64: 32 bitli int'da ham -e toʻlmaydi.
func powLoop(x float64, n int) float64 {
	e := int64(n)
	if e < 0 {
		x, e = 1/x, -e
	}
	r := 1.0
	for range e {
		r = mul(r, x)
	}
	return r
}

// powRec — xuddi shu, rekursiya bilan: har qavat bitta koʻpaytirish, chuqurlik n.
func powRec(x float64, n int) float64 {
	if n == 0 {
		return 1
	}
	return mul(x, powRec(x, n-1))
}

// myPow — LeetCode 50: x ning n-darajasi. Daraja har qavatda yarmiga boʻlinadi: O(log n).
// Manfiy n: x⁻ⁿ = 1 / (x · x^(−n−1)). −(n+1) har qanday int'da sigʻadi; −n esa eng kichik int'da
// toʻlib ketadi (int 32 bitli boʻlsa, n = −2³¹ da −n yana −2³¹: cheksiz rekursiya).
func myPow(x float64, n int) float64 {
	if n < 0 {
		return 1 / mul(x, myPow(x, -(n+1)))
	}
	if n == 0 {
		return 1
	}
	half := myPow(x, n/2)
	r := mul(half, half)
	if n%2 == 1 {
		r = mul(r, x)
	}
	return r
}
