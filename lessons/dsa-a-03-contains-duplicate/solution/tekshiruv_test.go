package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// Bu fayl videodagi uch yechimni va TASK.md vazifasini tekshiradi. Uni oʻzgartirmang.
// Hamma tekshiruv deterministik: misollar, chekka holatlar va qatʼiy seed'li tasodifiy kirishlar.
// Vaqt hech qayerda oʻlchanmaydi (oʻlchov — bench_test.go va bigo, tekshiruvga kirmaydi).

var dupCases = []struct {
	name string
	nums []int
	want bool
}{
	{"bitta ID", []int{40}, false},
	{"hammasi har xil", []int{12, 7, 40, 3}, false},
	{"oxirida takror", []int{12, 7, 40, 3, 12}, true},
	{"yonma-yon takror", []int{5, 5}, true},
	{"manfiy ID'lar", []int{-3, 8, -3}, true},
	{"chegaraviy qiymatlar", []int{1_000_000_000, -1_000_000_000, 0}, false},
}

func TestUchYechim(t *testing.T) {
	impls := map[string]func([]int) bool{
		"containsDuplicateBrute": containsDuplicateBrute,
		"containsDuplicateSort":  containsDuplicateSort,
		"containsDuplicate":      containsDuplicate,
	}
	for name, f := range impls {
		for _, c := range dupCases {
			if got := f(c.nums); got != c.want {
				t.Errorf("%s(%v) = %v, %v kutilgan (%s)", name, c.nums, got, c.want, c.name)
			}
		}
	}
}

// Sort versiyasi chaqiruvchining slice'ini oʻzgartirmasligi kerak (videodagi slices.Clone).
func TestSortKirishniBuzmaydi(t *testing.T) {
	in := []int{12, 7, 40, 3}
	containsDuplicateSort(in)
	if want := []int{12, 7, 40, 3}; !slices.Equal(in, want) {
		t.Errorf("containsDuplicateSort kirishni oʻzgartirdi: %v boʻlib qoldi, %v kutilgan (slices.Clone qayerda?)", in, want)
	}
}

// Uch yechim qatʼiy seed'li tasodifiy kirishlarda bir xil javob beradi (brute — oracle).
func TestUchYechimBirXil(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 217))
	for range 500 {
		nums := make([]int, r.IntN(30))
		for i := range nums {
			nums[i] = r.IntN(60) - 10
		}
		want := containsDuplicateBrute(nums)
		if got := containsDuplicateSort(nums); got != want {
			t.Fatalf("containsDuplicateSort(%v) = %v, brute %v", nums, got, want)
		}
		if got := containsDuplicate(nums); got != want {
			t.Fatalf("containsDuplicate(%v) = %v, brute %v", nums, got, want)
		}
	}
}

// ---- Vazifa: LeetCode 219 (TASK.md) ----

// nearbyBrute — oracle: har i uchun keyingi k ta elementni solishtiradi, O(n·k).
// Sekin, lekin toʻgʻriligi koʻrinib turadi; vazifadagi tez yechim shu bilan solishtiriladi.
func nearbyBrute(nums []int, k int) bool {
	for i := range nums {
		for j := i + 1; j < len(nums) && j-i <= k; j++ {
			if nums[i] == nums[j] {
				return true
			}
		}
	}
	return false
}

var nearbyCases = []struct {
	nums []int
	k    int
	want bool
	why  string
}{
	{[]int{7, 3, 9, 7}, 3, true, "7 lar 0- va 3-indeksda, masofa 3 = k: «koʻpi bilan k» — 3 ham kiradi"},
	{[]int{7, 3, 9, 7}, 2, false, "masofa 3, k = 2 dan katta"},
	{[]int{4, 1, 4, 4}, 1, true, "2- va 3-indeksdagi 4 lar yonma-yon: har ID'ning OXIRGI indeksini saqlang"},
	{[]int{5, 5}, 0, false, "k = 0: ikki xil indeks orasidagi masofa kamida 1"},
	{[]int{40}, 5, false, "bitta element: juftlik yoʻq"},
	{[]int{12, 7, 40, 3}, 10, false, "takror yoʻq, k katta boʻlsa ham"},
	{[]int{-3, 8, -3}, 2, true, "manfiy ID ham ID"},
	{[]int{9, 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 9}, 12, true, "9 lar 0- va 12-indeksda: masofa 12 = k, katta k'ni ham qisqartirmang"},
}

func TestVazifaNearbyMisollar(t *testing.T) {
	for _, c := range nearbyCases {
		if got := containsNearbyDuplicate(c.nums, c.k); got != c.want {
			t.Errorf("containsNearbyDuplicate(%v, k=%d) = %v, %v kutilgan: %s", c.nums, c.k, got, c.want, c.why)
		}
	}
}

func TestVazifaNearbyOracle(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 219))
	for range 2000 {
		nums := make([]int, r.IntN(200))
		for i := range nums {
			nums[i] = r.IntN(120) - 20
		}
		k := r.IntN(80)
		want := nearbyBrute(nums, k)
		if got := containsNearbyDuplicate(nums, k); got != want {
			in := fmt.Sprint(nums)
			t.Fatalf("containsNearbyDuplicate(%s, k=%d) = %v, sekin lekin toʻgʻri nearbyBrute esa %v deydi", in, k, got, want)
		}
	}
}
