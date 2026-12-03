package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"dsa/stress"
)

// Bu fayl videodagi yechimlarni va TASK.md vazifasini tekshiradi. Uni oʻzgartirmang.
// Hamma tekshiruv deterministik: misollar, chekka holatlar va qatʼiy seed'li tasodifiy
// kirishlarda sekin oracle bilan solishtirish. Vaqt hech qayerda oʻlchanmaydi.

// ---- LeetCode 125: Valid Palindrome ----

func TestPalindrome(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"Kiyik", true},
		{"Qiziq, qiziq!", true},
		{"olma", false},
		{"12 21", true},
		{"1a2", false},
		{" ", true}, // harf ham, raqam ham yoʻq: boʻsh qator palindrom
		{"Ab", false},
		{"Non: non", true},
	}
	for _, c := range cases {
		if got := isPalindrome(c.s); got != c.want {
			t.Errorf("isPalindrome(%q) = %v, %v kutilgan", c.s, got, c.want)
		}
	}
	// Rune darajasida koʻk palindrom emas: o va ʻ turli rune'lar (videodagi xato).
	uz := []struct {
		s         string
		runes, uz bool
	}{
		{"koʻk", false, true},
		{"Koʻk", false, true},
		{"gʻo gʻ", false, true}, // gʻ · o · gʻ
		{"oʻo", true, false},    // rune: o ʻ o; harf: oʻ · o
		{"tut", true, true},
		// Chegara (README): ASCII apostrof harf emas, cleanRunes uni tashlaydi: "o'o" → oo.
		{"o'o", true, true},
	}
	for _, c := range uz {
		if got := isPalindrome(c.s); got != c.runes {
			t.Errorf("isPalindrome(%q) = %v, %v kutilgan (rune darajasida)", c.s, got, c.runes)
		}
		if got := isPalindromeUz(c.s); got != c.uz {
			t.Errorf("isPalindromeUz(%q) = %v, %v kutilgan (oʻ, gʻ — bitta harf)", c.s, got, c.uz)
		}
	}
}

// randomText alifbodan qisqa matn yasaydi; yarim holatda uni oynadek aks ettiradi,
// aks holda palindromlar juda kam chiqadi.
func randomText(r *rand.Rand, alphabet []rune) string {
	w := make([]rune, r.IntN(7))
	for i := range w {
		w[i] = alphabet[r.IntN(len(alphabet))]
	}
	if r.IntN(2) == 0 {
		rev := slices.Clone(w)
		slices.Reverse(rev)
		w = append(w, rev[min(len(rev), r.IntN(2)):]...)
	}
	return string(w)
}

func TestPalindromeStress(t *testing.T) {
	latin := func(r *rand.Rand) string { return randomText(r, []rune("abA 1,")) }
	uzbek := func(r *rand.Rand) string { return randomText(r, []rune("ogʻkO ")) }
	stress.Check(t, 125, 2000, latin, isPalindrome, isPalindromeRev)
	stress.Check(t, 126, 2000, uzbek, isPalindromeUz, isPalindromeUzRev)
}

// ---- LeetCode 167: Two Sum II ----

// twoSumBrute — oracle: hamma juftlar, javob 1 dan sanaladi.
func twoSumBrute(numbers []int, target int) []int {
	for i := range numbers {
		for j := i + 1; j < len(numbers); j++ {
			if numbers[i]+numbers[j] == target {
				return []int{i + 1, j + 1}
			}
		}
	}
	return nil
}

func TestTwoSum(t *testing.T) {
	prices := []int{2, 3, 5, 7, 9, 12}
	if got := twoSum(prices, 16); !slices.Equal(got, []int{4, 5}) {
		t.Errorf("twoSum(%v, 16) = %v, [4 5] kutilgan (7 + 9; indekslar 1 dan)", prices, got)
	}
	if got := twoSum([]int{-3, 4}, 1); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("twoSum([-3 4], 1) = %v, [1 2] kutilgan", got)
	}
	if got := twoSum([]int{5, 5, 6}, 10); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("twoSum([5 5 6], 10) = %v, [1 2] kutilgan (bir xil qiymat, har xil indeks)", got)
	}
	n, target := pairAtEnd(1000)
	if got := twoSum(n, target); !slices.Equal(got, []int{999, 1000}) {
		t.Errorf("twoSum(pairAtEnd(1000)) = %v, [999 1000] kutilgan", got)
	}
}

type pairInput struct {
	nums   string // fmt.Sprint(numbers): stress.Check kirishni == bilan emas, faqat xabarda ishlatadi
	target int
	s      []int
}

func (p pairInput) String() string { return fmt.Sprintf("%s target %d", p.nums, p.target) }

func TestTwoSumStress(t *testing.T) {
	// Javobi aynan bitta boʻlgan saralangan kirish (asl masala shartidek).
	gen := func(r *rand.Rand) pairInput {
		for {
			s := stress.Ints(r, 2+r.IntN(9), -6, 6)
			slices.Sort(s)
			target := s[r.IntN(len(s))] + s[r.IntN(len(s))]
			count := 0
			for i := range s {
				for j := i + 1; j < len(s); j++ {
					if s[i]+s[j] == target {
						count++
					}
				}
			}
			if count == 1 {
				return pairInput{fmt.Sprint(s), target, s}
			}
		}
	}
	stress.Check(t, 167, 2000, gen,
		func(p pairInput) string { return fmt.Sprint(twoSum(p.s, p.target)) },
		func(p pairInput) string { return fmt.Sprint(twoSumBrute(p.s, p.target)) })
}

// ---- LeetCode 15: 3Sum ----

// sortedText uchliklar roʻyxatini tartibga keltirib matnga aylantiradi: tartib istalgan.
func sortedText(out [][]int) string {
	c := slices.Clone(out)
	for i := range c {
		c[i] = slices.Sorted(slices.Values(c[i]))
	}
	slices.SortFunc(c, slices.Compare)
	return fmt.Sprint(c)
}

func TestThreeSum(t *testing.T) {
	cases := []struct {
		nums []int
		want string
	}{
		{[]int{3, -1, -2, 0, -1, 1, 2}, "[[-2 -1 3] [-2 0 2] [-1 -1 2] [-1 0 1]]"},
		{[]int{0, 0, 0, 0}, "[[0 0 0]]"},
		{[]int{1, 2, -4}, "[]"},
		{[]int{-1, -1, 2, 2}, "[[-1 -1 2]]"},
	}
	for _, c := range cases {
		impls := []struct {
			name string
			f    func([]int) [][]int
		}{{"threeSum", threeSum}, {"threeSumBrute", threeSumBrute}}
		for _, im := range impls {
			in := slices.Clone(c.nums)
			if got := sortedText(im.f(in)); got != c.want {
				t.Errorf("%s(%v) = %s, %s kutilgan", im.name, c.nums, got, c.want)
			}
			if !slices.Equal(in, c.nums) {
				t.Errorf("%s kirish slice'ini oʻzgartirdi: %v → %v", im.name, c.nums, in)
			}
		}
	}
}

func TestThreeSumStress(t *testing.T) {
	gen := func(r *rand.Rand) []int { return stress.Ints(r, 3+r.IntN(10), -5, 5) }
	stress.Check(t, 15, 2000, gen,
		func(s []int) string { return sortedText(threeSum(s)) },
		func(s []int) string { return sortedText(threeSumBrute(s)) })
}

// ---- Vazifa: LeetCode 26 (TASK.md) ----

// removeDuplicatesOracle — yangi slice'ga har yangi qiymatni qoʻshadi. Sekin emas, lekin
// joyida ham emas: toʻgʻriligi koʻrinib turadi.
func removeDuplicatesOracle(nums []int) []int {
	var out []int
	for i, x := range nums {
		if i == 0 || x != nums[i-1] {
			out = append(out, x)
		}
	}
	return out
}

// runDedup removeDuplicates'ni nusxada ishga tushiradi va natija prefiksini qaytaradi.
func runDedup(t *testing.T, nums []int) (int, []int) {
	t.Helper()
	c := slices.Clone(nums)
	k := removeDuplicates(c)
	if k < 0 || k > len(c) {
		t.Fatalf("removeDuplicates(%v) = %d: k 0 … %d oraligʻida boʻlishi kerak", nums, k, len(c))
	}
	return k, c[:k]
}

func TestVazifaRemoveDuplicates(t *testing.T) {
	cases := []struct {
		nums []int
		why  string
	}{
		{[]int{101, 101, 102, 105, 105, 105, 107}, "takrorlar: 101 ikki, 105 uch marta"},
		{[]int{4, 4}, "ikkita bir xil"},
		{[]int{7, 7, 7, 7}, "hammasi bir xil"},
		{[]int{-3, -3, 0, 2, 2}, "manfiy ID ham boʻladi"},
		{[]int{1, 2, 3}, "takror yoʻq: hech narsa oʻzgarmaydi"},
		{[]int{5}, "bitta element"},
		{[]int{}, "boʻsh slice: k = 0"},
	}
	for _, c := range cases {
		want := removeDuplicatesOracle(c.nums)
		k, got := runDedup(t, c.nums)
		if k != len(want) || !slices.Equal(got, want) {
			t.Errorf("removeDuplicates(%v): k = %d, birinchi k element %v; k = %d va %v kutilgan (%s)",
				c.nums, k, got, len(want), want, c.why)
		}
	}
}

func TestVazifaRemoveDuplicatesStress(t *testing.T) {
	gen := func(r *rand.Rand) []int {
		s := stress.Ints(r, r.IntN(12), -3, 3) // kichik oraliq: takrorlar koʻp (DSA-A.07)
		slices.Sort(s)
		return s
	}
	stress.Check(t, 26, 2000, gen,
		func(s []int) string { _, got := runDedup(t, s); return fmt.Sprint(got) },
		func(s []int) string { return fmt.Sprint(removeDuplicatesOracle(s)) })
}

// Joyida: yangi slice ochilmasin. testing.AllocsPerRun bir chaqiruvga oʻrtacha ajratishlarni sanaydi — vaqt emas,
// sanoq, shuning uchun deterministik.
func TestVazifaRemoveDuplicatesJoyida(t *testing.T) {
	nums := make([]int, 1000)
	for i := range nums {
		nums[i] = i / 3
	}
	work := make([]int, len(nums))
	allocs := testing.AllocsPerRun(20, func() {
		copy(work, nums)
		removeDuplicates(work)
	})
	if allocs != 0 {
		t.Errorf("removeDuplicates %v marta xotira ajratdi, 0 kutilgan: joyida yozing, yangi slice ochmang", allocs)
	}
}

// ---- 🟡 Ixtiyoriy: LeetCode 11 (TASK.md) ----

func maxAreaBrute(height []int) int {
	best := 0
	for i := range height {
		for j := i + 1; j < len(height); j++ {
			best = max(best, min(height[i], height[j])*(j-i))
		}
	}
	return best
}

func TestQoshimchaMaxArea(t *testing.T) {
	if maxArea([]int{1, 1}) == -1 {
		t.Skip("🟡 ixtiyoriy: maxArea hali yozilmagan (TASK.md)")
	}
	if got := maxArea([]int{3, 9, 4, 8, 2, 6}); got != 24 {
		t.Errorf("maxArea([3 9 4 8 2 6]) = %d, 24 kutilgan: 9 va 6, min(9, 6) × (5 − 1) = 24", got)
	}
	gen := func(r *rand.Rand) []int { return stress.Ints(r, 2+r.IntN(10), 0, 9) }
	stress.Check(t, 11, 2000, gen, maxArea, maxAreaBrute)
}
