package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"dsa/stress"
)

// Bu fayl TASK.md vazifasini (LeetCode 1679, maxOperations) tekshiradi. Uni oʻzgartirmang.
// Hamma tekshiruv deterministik: misollar, chekka holatlar, qatʼiy seed'li stress test (oracle bilan),
// fuzz'ning boshlangʻich kirishlari va kod shakli (sikl ichida sikl yoʻq). Vaqt oʻlchanmaydi.

// maxOperationsBrute — oracle: har ishlatilmagan mahsulot uchun yigʻindisi k boʻladigan birinchi
// ishlatilmagan juftini qidiradi. O(n²): sekin, lekin har qadami koʻrinib turadi.
// Ochkoʻz tanlov bu yerda toʻgʻri: x faqat k−x bilan juftlashadi, qaysi k−x olinishi javobni oʻzgartirmaydi.
func maxOperationsBrute(nums []int, k int) int {
	used := make([]bool, len(nums))
	ops := 0
	for i := range nums {
		if used[i] {
			continue
		}
		for j := i + 1; j < len(nums); j++ {
			if !used[j] && nums[i]+nums[j] == k {
				used[i], used[j] = true, true
				ops++
				break
			}
		}
	}
	return ops
}

var vazifaMisollar = []struct {
	nums []int
	k    int
	want int
	why  string
}{
	{[]int{3000, 7000, 5000, 5000, 2000}, 10_000, 2, "3000+7000 va 5000+5000"},
	{[]int{1500, 8500, 4000, 6000, 4000}, 10_000, 2, "1500+8500 va 4000+6000; ikkinchi 4000 juftsiz"},
	{[]int{5000, 5000, 5000}, 10_000, 1, "uchta 5000: bittasi juftsiz qoladi (mahsulot ikki toʻplamga kirmaydi)"},
	{[]int{2000, 3000, 2000, 8000}, 5000, 1, "2000+3000; ikkinchi 2000 ga 3000 qolmadi, 8000 ga juft yoʻq"},
	{[]int{2000, 2000, 2000, 2000}, 4000, 2, "toʻrtta 2000: ikki juft"},
	{[]int{4000}, 8000, 0, "bitta mahsulot: juft yoʻq (oʻzi bilan juftlashmaydi)"},
	{[]int{1000, 2000}, 10_000, 0, "yigʻindi k emas"},
	{[]int{999_999_999, 1}, 1_000_000_000, 1, "asl masaladagi eng katta qiymatlar"},
}

func TestVazifaMisollar(t *testing.T) {
	for _, m := range vazifaMisollar {
		if got := maxOperations(slices.Clone(m.nums), m.k); got != m.want {
			t.Errorf("maxOperations(%v, k=%d) = %d, %d kutilgan: %s", m.nums, m.k, got, m.want, m.why)
		}
	}
}

// kirish — stress test uchun bitta kirish: narxlar va k.
type kirish struct {
	nums []int
	k    int
}

func TestVazifaStress(t *testing.T) {
	fast := func(in kirish) int { return maxOperations(slices.Clone(in.nums), in.k) }
	oracle := func(in kirish) int { return maxOperationsBrute(slices.Clone(in.nums), in.k) }
	// Kichik oraliq: takror narxlar va k/2 tez-tez chiqadi (chekka holatlar shular).
	gen := func(r *rand.Rand) kirish {
		return kirish{stress.Ints(r, r.IntN(15), 1, 10), 1 + r.IntN(20)}
	}
	stress.Check(t, 1, 2000, gen, fast, oracle)
	// Katta oraliq ham: xato faqat kichik qiymatlarda chiqmasin.
	gen2 := func(r *rand.Rand) kirish {
		return kirish{stress.Ints(r, r.IntN(200), 1, 100), 1 + r.IntN(200)}
	}
	stress.Check(t, 2, 500, gen2, fast, oracle)
}

// Fuzz: `go test -run FuzzMaxOperations -fuzz FuzzMaxOperations -fuzztime 30s .`
// Oddiy `go test .` faqat f.Add kirishlari va testdata/fuzz/FuzzMaxOperations/ dagi fayllarni ishlatadi.
func FuzzMaxOperations(f *testing.F) {
	f.Add([]byte{2, 6, 4, 4, 1}, uint8(9)) // narxlar [3 7 5 5 2], k = 10
	f.Add([]byte{1, 1, 1, 1}, uint8(3))    // [2 2 2 2], k = 4
	f.Add([]byte{4, 4, 4}, uint8(9))       // [5 5 5], k = 10
	f.Fuzz(func(t *testing.T, data []byte, k uint8) {
		nums := make([]int, len(data))
		for i, b := range data {
			nums[i] = int(b)%20 + 1 // narx 1 … 20
		}
		kk := int(k)%40 + 1 // k 1 … 40
		got := maxOperations(slices.Clone(nums), kk)
		if want := maxOperationsBrute(nums, kk); got != want {
			t.Errorf("maxOperations(%v, k=%d) = %d, oracle %d", nums, kk, got, want)
		}
	})
}

// Vazifaning asosiy sharti: juftlarni ikki ichma-ich sikl bilan qidirmaslik. Bu kod shaklini
// tekshiradi (vaqtni emas): funksiyada sikl ichida sikl, goto va sikl ichida slices/sort/strings
// chaqiruvi boʻlmasin (ular ham slice'ni aylanadi: yashirin ichki sikl).
func TestVazifaTez(t *testing.T) {
	funcs := localFuncs(t)
	fn := funcs["maxOperations"]
	if fn == nil {
		t.Fatal("maxOperations funksiyasi topilmadi (test boʻlmagan .go fayllarda)")
	}
	// Yordamchi funksiyalar ham hisobga olinadi: sikl ichida sikli bor funksiyani chaqirish ham ichki sikl.
	if hidden := loopCallInLoop(fn.Body, funcs); hidden != "" {
		t.Errorf("maxOperations'da sikl ichida %s chaqirilyapti, uning ichida ham sikl bor: bu yashirin ichki sikl, O(n²)", hidden)
	}
	if name := recursive(fn, funcs); name != "" {
		t.Errorf("%s oʻzini chaqiryapti (rekursiya): vazifa bitta sikl bilan yechiladi", name)
	}
	for name, f := range funcs {
		if name != "maxOperations" && calls(fn.Body, name) && nestedLoop(f.Body) {
			t.Errorf("maxOperations chaqiradigan %s ichida sikl ichida sikl bor: O(n²)", name)
		}
	}
	if nestedLoop(fn.Body) {
		t.Error("maxOperations ichida sikl ichida sikl bor: bu oracle bilan bir xil O(n²), n = 10⁵ da ~5·10⁹ amal.\n" +
			"TASK.md: map'da har narx necha marta kutayotganini saqlang yoki saralab ikki uchdan yuring.")
	}
	if usesGoto(fn.Body) {
		t.Error("maxOperations'da goto bor: sikl for bilan boʻlsin")
	}
	if callInLoop(fn.Body) {
		t.Error("maxOperations'da sikl ichida slices/sort/strings chaqiruvi bor: u ham slice'ni aylanadi (yashirin ichki sikl)")
	}
}

// localFuncs: papkadagi test boʻlmagan .go fayllardagi hamma oddiy funksiyalar (metodlar emas), nomi boʻyicha.
func localFuncs(t *testing.T) map[string]*ast.FuncDecl {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]*ast.FuncDecl{}
	fset := token.NewFileSet()
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("%s oʻqilmadi: %v", path, err)
		}
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Body != nil {
				out[fd.Name.Name] = fd
			}
		}
	}
	return out
}

// calls: body ichida name funksiyasi chaqirilganmi.
func calls(body *ast.BlockStmt, name string) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if id, ok := c.Fun.(*ast.Ident); ok && id.Name == name {
				found = true
			}
		}
		return !found
	})
	return found
}

// hasLoop: funksiya (yoki u chaqiradigan mahalliy funksiyalar) ichida sikl bormi.
func hasLoop(fd *ast.FuncDecl, funcs map[string]*ast.FuncDecl, seen map[string]bool) bool {
	if seen[fd.Name.Name] {
		return false
	}
	seen[fd.Name.Name] = true
	found := false
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if isLoop(n) {
			found = true
		}
		if c, ok := n.(*ast.CallExpr); ok {
			if id, ok := c.Fun.(*ast.Ident); ok && funcs[id.Name] != nil && hasLoop(funcs[id.Name], funcs, seen) {
				found = true
			}
		}
		return !found
	})
	return found
}

// loopCallInLoop: sikl ichida sikli bor mahalliy funksiya chaqirilganmi; topilsa, uning nomi.
func loopCallInLoop(body *ast.BlockStmt, funcs map[string]*ast.FuncDecl) string {
	name := ""
	ast.Inspect(body, func(n ast.Node) bool {
		if name != "" {
			return false
		}
		if isLoop(n) {
			ast.Inspect(loopBody(n), func(c ast.Node) bool {
				if call, ok := c.(*ast.CallExpr); ok {
					if id, ok := call.Fun.(*ast.Ident); ok && funcs[id.Name] != nil && hasLoop(funcs[id.Name], funcs, map[string]bool{}) {
						name = id.Name
					}
				}
				return name == ""
			})
		}
		return name == ""
	})
	return name
}

// recursive: fd dan boshlab mahalliy chaqiruvlar zanjirida sikl (rekursiya) bormi; topilsa, funksiya nomi.
func recursive(fd *ast.FuncDecl, funcs map[string]*ast.FuncDecl) string {
	var walk func(name string, path map[string]bool) string
	walk = func(name string, path map[string]bool) string {
		if path[name] {
			return name
		}
		path[name] = true
		defer delete(path, name)
		res := ""
		ast.Inspect(funcs[name].Body, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok && res == "" {
				if id, ok := c.Fun.(*ast.Ident); ok && funcs[id.Name] != nil {
					res = walk(id.Name, path)
				}
			}
			return res == ""
		})
		return res
	}
	return walk(fd.Name.Name, map[string]bool{})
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
