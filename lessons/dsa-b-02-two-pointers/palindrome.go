package main

import (
	"slices"
	"unicode"
)

// LeetCode 125. Valid Palindrome (asl imzo): https://leetcode.com/problems/valid-palindrome/
// Matndan harf va raqamlarni olib, katta-kichik harfni farqlamasdan, u chapdan ham, oʻngdan ham
// bir xil oʻqiladimi? Asl masalada matn faqat ASCII belgilardan iborat.
func isPalindrome(s string) bool {
	return mirror(cleanRunes(s))
}

// cleanRunes matndan faqat harf va raqamlarni oladi, kichik harfga oʻtkazib (unicode paketi).
func cleanRunes(s string) []rune {
	var r []rune
	for _, c := range s {
		if unicode.IsLetter(c) || unicode.IsDigit(c) {
			r = append(r, unicode.ToLower(c))
		}
	}
	return r
}

// mirror — ikki koʻrsatkich: i chapdan, j oʻngdan, uchrashguncha yoki oʻtishguncha yuradi.
func mirror(r []rune) bool {
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		if r[i] != r[j] {
			return false
		}
	}
	return true
}

// Bizning kengaytmamiz (asl masalada yoʻq): oʻzbekcha matn harflar boʻyicha.
// oʻ va gʻ — bitta harf, lekin ikki rune (o + ʻ, U+02BB; GB-2.10). Kirill yozuvida ular
// bittadan rune: ў va ғ. cleanLetters juftni shu bitta rune'ga aylantiradi, mirror oʻzgarmaydi.
// (sh, ch, ng ham alifboda bitta harf, lekin bu kengaytma ularni hal qilmaydi: README.)
var joined = map[rune]rune{'o': 'ў', 'g': 'ғ'}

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

func isPalindromeUz(s string) bool {
	return mirror(cleanLetters(s))
}

// Oracle'lar (sekin, lekin toʻgʻriligi koʻrinib turadi): teskari nusxa bilan solishtirish.
// Ikki koʻrsatkichli mirror bilan kod boʻlishmaydi (DSA-A.07 qoidasi).
func isPalindromeRev(s string) bool   { return equalReversed(cleanRunes(s)) }
func isPalindromeUzRev(s string) bool { return equalReversed(cleanLetters(s)) }

func equalReversed(r []rune) bool {
	rev := slices.Clone(r)
	slices.Reverse(rev)
	return slices.Equal(r, rev)
}
