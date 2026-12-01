package main

import (
	"fmt"
	"unicode"
)

// Videodagi ishga tushirish: isPalindrome (rune darajasida) misolda va oʻzbekcha "koʻk" soʻzida.
// Funksiyalar papka ildizidagi palindrome.go'dagi bilan aynan bir xil.
func main() {
	fmt.Println(isPalindrome("Qiziq, qiziq!"), isPalindrome("koʻk"))
}

func isPalindrome(s string) bool {
	return mirror(cleanRunes(s))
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
