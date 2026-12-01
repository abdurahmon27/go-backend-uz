package main

import (
	"fmt"
	"unicode"
)

// Videodagi ishga tushirish: tuzatilgan isPalindromeUz (oʻ, gʻ — bitta harf).
// Funksiyalar papka ildizidagi palindrome.go'dagi bilan aynan bir xil.
func main() {
	fmt.Println(isPalindromeUz("Qiziq, qiziq!"), isPalindromeUz("koʻk"))
}

var joined = map[rune]rune{'o': 'ў', 'g': 'ғ'}

func isPalindromeUz(s string) bool {
	return mirror(cleanLetters(s))
}

func cleanLetters(s string) []rune {
	var r []rune
	for _, c := range cleanRunes(s) {
		n := len(r)
		if c == 'ʻ' && n > 0 && joined[r[n-1]] != 0 {
			r[n-1] = joined[r[n-1]]
			continue
		}
		r = append(r, c)
	}
	return r
}

func cleanRunes(s string) []rune {
	var r []rune
	for _, c := range s {
		if unicode.IsLetter(c) || unicode.IsDigit(c) {
			r = append(r, unicode.ToLower(c))
		}
	}
	return r
}

func mirror(r []rune) bool {
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		if r[i] != r[j] {
			return false
		}
	}
	return true
}
