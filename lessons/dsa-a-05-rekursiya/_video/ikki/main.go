// ikki: myPow'da yarmini saqlamay, ikki marta chaqirish — koʻpaytirishlar soni (oraliq savol).
package main

import "fmt"

var muls int

func mul(a, b float64) float64 {
	muls++
	return a * b
}

// myPowIkki — xato: half oʻzgaruvchiga saqlanmagan, myPow(x, n/2) ikki marta chaqiriladi.
func myPowIkki(x float64, n int) float64 {
	if n == 0 {
		return 1
	}
	r := mul(myPowIkki(x, n/2), myPowIkki(x, n/2))
	if n%2 == 1 {
		r = mul(r, x)
	}
	return r
}

func main() {
	for _, n := range []int{1000, 1_000_000} {
		muls = 0
		myPowIkki(1.0000001, n)
		fmt.Printf("n = %d: %d koʻpaytirish\n", n, muls)
	}
}
