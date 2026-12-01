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

// normalize guruhlarni bir xil tartibga keltiradi: map tartibi tasodifiy (GB-2.02),
// shuning uchun guruhlar ham, guruh ichidagi soʻzlar ham saralanadi.
func normalize(groups [][]string) [][]string {
	out := make([][]string, len(groups))
	for i, g := range groups {
		out[i] = slices.Clone(g)
		slices.Sort(out[i])
	}
	slices.SortFunc(out, slices.Compare)
	return out
}

func equalGroups(a, b [][]string) bool {
	return slices.EqualFunc(normalize(a), normalize(b), slices.Equal)
}

var anagramCases = []struct {
	s, t string
	want bool
}{
	{"sut", "tus", true},
	{"non", "nok", false},
	{"aab", "abb", false}, // harflar bir xil, sanoq har xil
	{"a", "ab", false},
	{"", "", true},
	{"kon", "nok", true},
}

func TestIsAnagram(t *testing.T) {
	impls := map[string]func(string, string) bool{"isAnagram": isAnagram, "isAnagram26": isAnagram26}
	for name, f := range impls {
		for _, c := range anagramCases {
			if got := f(c.s, c.t); got != c.want {
				t.Errorf("%s(%q, %q) = %v, %v kutilgan", name, c.s, c.t, got, c.want)
			}
		}
	}
	// Oracle oʻzbekcha matnda ham toʻgʻri.
	if !isAnagram("gʻoz", "zogʻ") || isAnagram("oʻrik", "orik") {
		t.Errorf("isAnagram oʻzbekcha harflarda xato: gʻoz/zogʻ true, oʻrik/orik false kutilgan")
	}
}

var groupInput = []string{"sut", "nok", "mol", "kon", "tus", "non", "lom"}
var groupWant = [][]string{{"sut", "tus"}, {"nok", "kon"}, {"mol", "lom"}, {"non"}}

func TestGroupAnagrams(t *testing.T) {
	impls := map[string]func([]string) [][]string{
		"groupBrute": groupBrute, "groupAnagrams": groupAnagrams, "groupAnagrams26": groupAnagrams26,
	}
	for name, f := range impls {
		if got := f(groupInput); !equalGroups(got, groupWant) {
			t.Errorf("%s(%q) = %q, %q kutilgan (tartib ahamiyatsiz)", name, groupInput, got, groupWant)
		}
		if got := f(nil); len(got) != 0 {
			t.Errorf("%s(nil) = %q, boʻsh natija kutilgan", name, got)
		}
	}
	uz := []string{"gʻoz", "oʻrik", "zogʻ"}
	uzWant := [][]string{{"gʻoz", "zogʻ"}, {"oʻrik"}}
	for name, f := range map[string]func([]string) [][]string{"groupBrute": groupBrute, "groupAnagrams": groupAnagrams} {
		if got := f(uz); !equalGroups(got, uzWant) {
			t.Errorf("%s(%q) = %q, %q kutilgan", name, uz, got, uzWant)
		}
	}
}

// randomWords alifbodagi rune'lardan 0 … 12 ta qisqa soʻz yasaydi: alifbo kichik,
// shuning uchun anagramlar koʻp chiqadi va xato tez topiladi (DSA-A.07 qoidasi).
func randomWords(r *rand.Rand, alphabet []rune) []string {
	words := make([]string, r.IntN(13))
	for i := range words {
		words[i] = string(randomRunes(r, alphabet, 4))
	}
	return words
}

func randomRunes(r *rand.Rand, alphabet []rune, max int) []rune {
	w := make([]rune, r.IntN(max+1))
	for i := range w {
		w[i] = alphabet[r.IntN(len(alphabet))]
	}
	return w
}

// asText guruhlarni normalize qilib matnga aylantiradi: stress.Check javoblarni == bilan
// solishtiradi, [][]string esa comparable emas.
func asText(f func([]string) [][]string) func([]string) string {
	return func(words []string) string { return fmt.Sprintf("%q", normalize(f(words))) }
}

// Tez yechimlar qatʼiy seed'li tasodifiy kirishlarda oracle (groupBrute, isAnagram) bilan bir xil.
func TestOracleStress(t *testing.T) {
	latin := func(r *rand.Rand) []string { return randomWords(r, []rune("abc")) }
	uzbek := func(r *rand.Rand) []string { return randomWords(r, []rune("ogzʻ")) }
	oracle := asText(groupBrute)
	stress.Check(t, 1, 1000, latin, asText(groupAnagrams), oracle)
	stress.Check(t, 2, 1000, latin, asText(groupAnagrams26), oracle)
	stress.Check(t, 3, 1000, uzbek, asText(groupAnagrams), oracle)

	pair := func(r *rand.Rand) [2]string {
		return [2]string{string(randomRunes(r, []rune("abc"), 5)), string(randomRunes(r, []rune("abc"), 5))}
	}
	stress.Check(t, 4, 1000, pair,
		func(p [2]string) bool { return isAnagram26(p[0], p[1]) },
		func(p [2]string) bool { return isAnagram(p[0], p[1]) })
}

// ---- Vazifa: LeetCode 383 (TASK.md) ----

// canConstructBrute — oracle: yozuvning har harfi uchun qutidan hali ishlatilmagan
// bir xil plitani qidiradi va uni band qiladi. O(n·m), lekin toʻgʻriligi koʻrinib turadi.
func canConstructBrute(ransomNote, magazine string) bool {
	tiles := []rune(magazine)
	used := make([]bool, len(tiles))
	for _, r := range ransomNote {
		found := false
		for i, x := range tiles {
			if !used[i] && x == r {
				used[i], found = true, true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

var ransomCases = []struct {
	note, magazine string
	want           bool
	why            string
}{
	{"non", "nnoo", true, "n ikkita, o bitta kerak: ikkalasi bor"},
	{"non", "nok", false, "n ikkita kerak, qutida bitta"},
	{"sut", "tus", true, "plitalar tartibi ahamiyatsiz"},
	{"", "abc", true, "boʻsh yozuv har doim yigʻiladi"},
	{"a", "", false, "quti boʻsh"},
	{"oʻrik", "kiroʻ", true, "ʻ ham plita: oʻ = o + ʻ (GB-2.10)"},
	{"oʻrik", "orik", false, "ʻ plitasi yoʻq"},
	{"gʻoz", "zogʻ", true, "anagram har doim yigʻiladi"},
	{"choy", "chooy", true, "ortiqcha plita qolishi mumkin"},
	{"ʻ", "ʊ»", false, "baytlari oʻxshash, lekin boshqa harflar: baytni emas, rune'ni sanang"},
}

func TestVazifaCanConstruct(t *testing.T) {
	for _, c := range ransomCases {
		if got := canConstruct(c.note, c.magazine); got != c.want {
			t.Errorf("canConstruct(%q, %q) = %v, %v kutilgan: %s", c.note, c.magazine, got, c.want, c.why)
		}
	}
}

func TestVazifaCanConstructOracle(t *testing.T) {
	gen := func(r *rand.Rand) [2]string {
		alphabet := []rune("aonʻʊ»") // ʻ, ʊ, » — bir xil baytlarga ega turli rune'lar
		return [2]string{string(randomRunes(r, alphabet, 6)), string(randomRunes(r, alphabet, 10))}
	}
	stress.Check(t, 383, 2000, gen,
		func(p [2]string) bool { return canConstruct(p[0], p[1]) },
		func(p [2]string) bool { return canConstructBrute(p[0], p[1]) })
}
