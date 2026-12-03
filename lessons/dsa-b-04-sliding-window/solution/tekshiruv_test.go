package main

import (
	"bytes"
	"dsa/stress"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

// Mustaqil oracle: butun ko'rilgan prefiksni har safar qayta tekshiradi.
func errorsOracle(events []Event) []int {
	out := make([]int, len(events))
	for i, current := range events {
		for _, e := range events[:i+1] {
			if current.At-e.At < 60 && e.Failed {
				out[i]++
			}
		}
	}
	return out
}
func fromEvents(events []Event) []int {
	return countErrors(len(events), func(i int) Event { return events[i] })
}
func TestErrorsExamples(t *testing.T) {
	for _, c := range []struct {
		e    []Event
		want []int
	}{
		{nil, []int{}},
		{[]Event{{0, true}}, []int{1}},
		{[]Event{{0, true}, {59, true}, {60, false}, {119, true}, {120, true}}, []int{1, 2, 1, 1, 2}},
		{[]Event{{4, true}, {4, false}, {4, true}, {64, false}}, []int{1, 1, 2, 0}},
		{[]Event{{0, false}, {200, true}, {400, false}}, []int{0, 1, 0}},
	} {
		if got := fromEvents(c.e); !slices.Equal(got, c.want) {
			t.Fatalf("TASK.md: %v uchun %v kutilgan, %v qaytdi; aynan 60 soniyalik hodisani chiqaring", c.e, c.want, got)
		}
	}
}
func TestErrorsStress(t *testing.T) {
	gen := func(r *rand.Rand) []Event {
		events := make([]Event, r.IntN(35))
		var now int64
		for i := range events {
			now += int64(r.IntN(70))
			events[i] = Event{now, r.IntN(3) == 0}
		}
		return events
	}
	stress.Check(t, 607, 2000, gen,
		func(e []Event) string { return fmt.Sprint(fromEvents(e)) },
		func(e []Event) string { return fmt.Sprint(errorsOracle(e)) })
}
func TestErrorsReads(t *testing.T) {
	for _, gap := range []int64{0, 1, 60, 1000} {
		const n = 4096
		reads := 0
		got := countErrors(n, func(i int) Event {
			if i < 0 || i >= n {
				t.Fatalf("TASK.md: at(%d) chegaradan tashqarida", i)
			}
			reads++
			if reads > 3*n {
				t.Fatalf("TASK.md: qayta skanerlash: %d o'qish, chegara %d; chap indeksni faqat oldinga suring", reads, 3*n)
			}
			return Event{int64(i) * gap, i%2 == 0}
		})
		if len(got) != n {
			t.Fatalf("TASK.md: %d javob kutilgan, %d qaytdi", n, len(got))
		}
		// Katta kirishning ham javobini tekshiring: faqat sanoq byudjeti yetarli emas.
		for i, v := range got {
			want := 0
			if gap == 0 {
				want = i/2 + 1
			} else {
				for j := i; j >= 0 && int64(i-j)*gap < 60; j-- {
					if j%2 == 0 {
						want++
					}
				}
			}
			if v != want {
				t.Fatalf("TASK.md: gap=%d, i=%d: %d kutilgan, %d qaytdi", gap, i, want, v)
			}
		}
	}
}

// Natijadan tashqari kirishni keshga yig'ib, o'sha keshni qayta skanerlash ham
// vazifaga javob emas. Bu laboratoriyada faqat natija slice'i ajratiladi.
func TestErrorsStorage(t *testing.T) {
	const n = 4096
	at := func(i int) Event { return Event{int64(i), i%2 == 0} }
	allocations := testing.AllocsPerRun(10, func() { resultForCheck = countErrors(n, at) })
	if allocations > 1 {
		t.Fatalf("TASK.md: natija uchun 1 ajratish yetadi; %.0f bo'ldi; hodisalarni boshqa slice'ga yig'mang", allocations)
	}
}

var resultForCheck []int

// TestErrorsWork tekshirilayotgan errors.go nusxasidagi HAR SIKL boshiga qadam
// hisoblagichini qo'shadi. Shunday qilib at orqali o'qishdan tashqari, natija
// slice'ini kesh qilib qayta skanerlash ham deterministik rad etiladi.
// Fayl faqat t.TempDir ichida yoziladi; foydalanuvchi kodi o'zgarmaydi.
// Vaqt bo'yicha tezlik talabi yo'q: 4*n dan ko'p sikl iteratsiyasi — xato.
func TestErrorsWork(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "errors.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(file, func(node ast.Node) bool {
		var body *ast.BlockStmt
		switch loop := node.(type) {
		case *ast.ForStmt:
			body = loop.Body
		case *ast.RangeStmt:
			body = loop.Body
		default:
			return true
		}
		// Kichik tayyor funksiya tanasi ikki operator uchun AST shabloni bo'ladi.
		guard, err := parser.ParseFile(token.NewFileSet(), "guard.go", `package main
  func guard(){
   _dsaWindowWork++
   if _dsaWindowWork>_dsaWindowLimit {panic("TASK.md: qayta skanerlash: sikl qadamlar soni 4*n dan oshdi")}
  }`, 0)
		if err != nil {
			t.Fatal(err)
		}
		statements := guard.Decls[0].(*ast.FuncDecl).Body.List
		body.List = append(statements, body.List...)
		return true
	})
	var instrumented bytes.Buffer
	if err := printer.Fprint(&instrumented, fset, file); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	code := filepath.Join(dir, "errors.go")
	driver := filepath.Join(dir, "main.go")
	if err := os.WriteFile(code, instrumented.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	const main = `package main
 var _dsaWindowWork,_dsaWindowLimit int
 func main(){
  const n=4096
  for _,gap:=range []int64{0,1,60,1000}{
   _dsaWindowWork=0;_dsaWindowLimit=4*n
   countErrors(n,func(i int)Event{return Event{int64(i)*gap,i%2==0}})
  }
 }`
	if err := os.WriteFile(driver, []byte(main), 0600); err != nil {
		t.Fatal(err)
	}
	// os/exec Command Go'ning o'zini ishga tushiradi; testdagi Go toolchain ishlatiladi.
	cmd := exec.Command(filepath.Join(runtime.GOROOT(), "bin", "go"), "run", code, driver)
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=go1.27.4", "CGO_ENABLED=0")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("TASK.md: sikl qadam tekshiruvi o'tmadi: %s", output)
	}
}
