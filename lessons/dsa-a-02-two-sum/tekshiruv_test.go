package dsa

import (
	"go/ast"
	"go/parser"
	"go/token"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// --- Two Sum (videodagi kod) ---

func TestTwoSum(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   []int
	}{
		{"sovgʻa kartasi", []int{500_000, 120_000, 300_000, 700_000}, 1_000_000, []int{2, 3}},
		{"oʻzi bilan emas", []int{500_000, 250_000, 750_000}, 1_000_000, []int{1, 2}},
		{"bir xil narx", []int{400_000, 400_000}, 800_000, []int{0, 1}},
		{"manfiy", []int{-3, 8, 5}, 2, []int{0, 2}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, f := range []struct {
				name string
				fn   func([]int, int) []int
			}{{"twoSumBrute", twoSumBrute}, {"twoSum", twoSum}} {
				got := f.fn(tc.nums, tc.target)
				slices.Sort(got)
				if !slices.Equal(got, tc.want) {
					t.Errorf("%s(%v, %d): %v kutilgan, %v qaytdi", f.name, tc.nums, tc.target, tc.want, got)
				}
			}
		})
	}
}

// twoSum har tasodifiy kirishda toʻgʻri juft qaytaradimi (sekin twoSumBrute — oracle).
func TestTwoSumOracle(t *testing.T) {
	r := rand.New(rand.NewPCG(2026, 12))
	for range 2000 {
		nums := make([]int, 2+r.IntN(30))
		for i := range nums {
			nums[i] = r.IntN(40) - 20
		}
		target := r.IntN(80) - 40
		want := twoSumBrute(nums, target)
		got := twoSum(nums, target)
		if (want == nil) != (got == nil) {
			t.Fatalf("twoSum(%v, %d) = %v, sekin yechim %v topdi", nums, target, got, want)
		}
		if got != nil && (len(got) != 2 || got[0] == got[1] || nums[got[0]]+nums[got[1]] != target) {
			t.Fatalf("twoSum(%v, %d) = %v: bu juft emas", nums, target, got)
		}
	}
}

// --- Vazifa: numIdenticalPairs (LeetCode 1512) ---

// goodPairsSlow — sekin, lekin aniq javob (oracle). Uni oʻzgartirmang.
func goodPairsSlow(nums []int) int {
	count := 0
	for i := range nums {
		for j := i + 1; j < len(nums); j++ {
			if nums[i] == nums[j] {
				count++
			}
		}
	}
	return count
}

func TestGoodPairs(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{[]int{7, 3, 7, 7, 3, 5}, 4},
		{[]int{12, 12, 12, 12}, 6},
		{[]int{4, 5, 6}, 0},
		{[]int{42}, 0},
		{[]int{}, 0},
		{[]int{1, 9, 1, 9, 17}, 2},
		{[]int{0, -4, 0, -4, -4}, 4},
		{[]int{1_000_000_000, 8, 1_000_000_000, 1_000_000_008}, 1},
	}
	for _, tc := range tests {
		if got := numIdenticalPairs(tc.nums); got != tc.want {
			t.Errorf("numIdenticalPairs(%v): %d kutilgan, %d qaytdi", tc.nums, tc.want, got)
		}
	}
}

func TestGoodPairsOracle(t *testing.T) {
	r := rand.New(rand.NewPCG(1512, 1))
	for range 2000 {
		ids := []int{-1_000_000_000, -7, 0, 1, 9, 17, 4096, 1_000_000_000}
		nums := make([]int, r.IntN(60))
		for i := range nums {
			nums[i] = ids[r.IntN(len(ids))]
		}
		if got, want := numIdenticalPairs(nums), goodPairsSlow(nums); got != want {
			t.Fatalf("numIdenticalPairs(%v): %d kutilgan (sekin yechim), %d qaytdi", nums, want, got)
		}
	}
}

// Vazifaning asosiy sharti: har juftni solishtirmaslik. Bu kod uslubini tekshiradi (vaqtni emas):
// funksiyada sikl ichida sikl, goto, sikl ichida slices/sort/strings chaqiruvi boʻlmasin va map ishlatilsin.
func TestGoodPairsBirOtish(t *testing.T) {
	fn := findFunc(t, "numIdenticalPairs", false)
	if fn == nil {
		t.Fatal("numIdenticalPairs funksiyasi topilmadi (test boʻlmagan .go fayllarda)")
	}
	if nestedLoop(fn.Body) {
		t.Error("numIdenticalPairs ichida hali sikl ichida sikl bor: n ta buyurtmada n·(n−1)/2 juft solishtiriladi.\n" +
			"TASK.md: har ID necha marta koʻringanini map'da sanab, roʻyxatdan bir marta oʻting.")
	}
	if usesGoto(fn.Body) {
		t.Error("numIdenticalPairs'da goto bor: sikl for bilan, bitta boʻlsin")
	}
	if callInLoop(fn.Body) {
		t.Error("numIdenticalPairs'da sikl ichida slices/sort/strings chaqiruvi bor: u ham roʻyxatni aylanadi (yashirin ichki sikl)")
	}
	if !usesMap(fn.Body) {
		t.Error("numIdenticalPairs map ishlatmayapti: TASK.md — har ID necha marta uchraganini map'da saqlang")
	}
}

// 🟡 ixtiyoriy: BenchmarkGoodPairs b.Loop bilan.
func TestBenchmarkGoodPairs(t *testing.T) {
	fn := findFunc(t, "BenchmarkGoodPairs", true)
	if fn == nil {
		t.Skip("🟡 ixtiyoriy: BenchmarkGoodPairs hali yoʻq (TASK.md, 2-qism)")
	}
	found := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if f, ok := n.(*ast.ForStmt); ok {
			if c, ok := f.Cond.(*ast.CallExpr); ok {
				if s, ok := c.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "Loop" && callsFunc(f.Body, "numIdenticalPairs") {
					found = true
				}
			}
		}
		return true
	})
	if !found {
		t.Error("BenchmarkGoodPairs'da «for b.Loop() { numIdenticalPairs(…) }» sikli yoʻq: oʻlchanadigan chaqiruv shu sikl ichida boʻlsin")
	}
}

func findFunc(t *testing.T, name string, inTests bool) *ast.FuncDecl {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") != inTests {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, path, src, 0)
		if err != nil {
			t.Fatalf("%s oʻqilmadi: %v", path, err)
		}
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == name && fd.Recv == nil {
				return fd
			}
		}
	}
	return nil
}

// nestedLoop: sikl ichida (nomsiz funksiyalar ichida ham) yana sikl bormi.
func nestedLoop(body *ast.BlockStmt) bool {
	nested := false
	ast.Inspect(body, func(n ast.Node) bool {
		if nested {
			return false
		}
		if isLoop(n) {
			ast.Inspect(loopBody(n), func(c ast.Node) bool {
				if isLoop(c) {
					nested = true
				}
				return !nested
			})
		}
		return !nested
	})
	return nested
}

func isLoop(n ast.Node) bool {
	switch n.(type) {
	case *ast.ForStmt, *ast.RangeStmt:
		return true
	}
	return false
}

func loopBody(n ast.Node) *ast.BlockStmt {
	switch l := n.(type) {
	case *ast.ForStmt:
		return l.Body
	case *ast.RangeStmt:
		return l.Body
	}
	return nil
}

func usesGoto(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if b, ok := n.(*ast.BranchStmt); ok && b.Tok == token.GOTO {
			found = true
		}
		return !found
	})
	return found
}

// callInLoop: sikl ichida slices., sort. yoki strings. paketi funksiyasi chaqirilganmi.
func callInLoop(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if isLoop(n) {
			ast.Inspect(loopBody(n), func(c ast.Node) bool {
				if call, ok := c.(*ast.CallExpr); ok {
					if s, ok := call.Fun.(*ast.SelectorExpr); ok {
						if id, ok := s.X.(*ast.Ident); ok && (id.Name == "slices" || id.Name == "sort" || id.Name == "strings") {
							found = true
						}
					}
				}
				return !found
			})
		}
		return !found
	})
	return found
}

func usesMap(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if _, ok := n.(*ast.MapType); ok {
			found = true
		}
		return !found
	})
	return found
}

func callsFunc(body *ast.BlockStmt, name string) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if id, ok := call.Fun.(*ast.Ident); ok && id.Name == name {
				found = true
			}
		}
		return !found
	})
	return found
}
