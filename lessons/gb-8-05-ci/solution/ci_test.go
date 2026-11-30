// GB-8.05 vazifasining tekshiruvi (TASK.md): .github/workflows/ci.yml va staticcheck topgan nom.
// Postgres, Docker va internet kerak emas:
//
//	go test . -run CI
//
// Fayl YAML'ni toʻliq tahlil qilmaydi: kursdagi ci.yml shaklini (bir qatorli `run:`) qator boʻyicha tekshiradi.
// Bu faylni oʻzgartirmang.
package bozor

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const workflow = ".github/workflows/ci.yml"

// runLines — ci.yml'dagi har `run:` qatorining buyrugʻi, fayldagi tartibda.
func runLines(t *testing.T) (string, []string) {
	t.Helper()
	b, err := os.ReadFile(workflow)
	if err != nil {
		t.Fatalf("%s oʻqilmadi: %v", workflow, err)
	}
	var runs []string
	for _, m := range regexp.MustCompile(`(?m)^\s+run:\s*(.+)$`).FindAllStringSubmatch(string(b), -1) {
		runs = append(runs, strings.TrimSpace(m[1]))
	}
	return string(b), runs
}

// index — buyrugʻida sub boʻlgan birinchi run qatorining tartib raqami; yoʻq boʻlsa -1.
func index(runs []string, sub string) int {
	for i, r := range runs {
		if strings.Contains(r, sub) {
			return i
		}
	}
	return -1
}

// Videoda qurilgan qadamlar: buzilmagan boʻlishi kerak.
func TestCIVideo(t *testing.T) {
	yml, runs := runLines(t)
	for _, want := range []string{`gofmt -l . && test -z "$(gofmt -l .)"`, "go vet ./...", "go test -race ./...",
		"go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...", "docker build"} {
		if index(runs, want) < 0 {
			t.Errorf("ci.yml'da «run: %s» qadami yoʻq (videodagi qadam)", want)
		}
	}
	for _, m := range regexp.MustCompile(`(?m)uses:\s*(\S+)`).FindAllStringSubmatch(yml, -1) {
		if !regexp.MustCompile(`@[0-9a-f]{40}$`).MatchString(m[1]) {
			t.Errorf("«uses: %s» — action toʻliq commit SHA'si (40 belgi) bilan qotirilmagan", m[1])
		}
	}
}

// 1-qadam: staticcheck qadami — aniq versiya bilan, go vet'dan keyin, testlardan oldin.
func TestCIStaticcheck(t *testing.T) {
	_, runs := runLines(t)
	i := index(runs, "staticcheck")
	if i < 0 {
		t.Fatalf("ci.yml'da staticcheck qadami yoʻq (TASK.md, 1-qadam).\n  kutilgan: run: go run honnef.co/go/tools/cmd/staticcheck@2026.2.2 ./...")
	}
	r := runs[i]
	if !regexp.MustCompile(`^go run honnef\.co/go/tools/cmd/staticcheck@(v?\d+\.\d+\.\d+) \./\.\.\.$`).MatchString(r) {
		t.Errorf("staticcheck qadami: «%s»\n  kutilgan: go run honnef.co/go/tools/cmd/staticcheck@<aniq versiya> ./... (@latest emas: ertaga boshqa versiya ishlaydi; TASK.md, 1-qadam)", r)
	}
	if vet, test := index(runs, "go vet"), index(runs, "go test"); !(vet < i && i < test) {
		t.Errorf("staticcheck qadami go vet'dan keyin va go test -race'dan oldin boʻlsin (TASK.md, 1-qadam)")
	}
}

// 1-qadam: staticcheck topgan ST1012 tuzatilgan — xato qiymati saqlanadigan oʻzgaruvchining nomi err bilan boshlanadi.
func TestCIStaticcheckST1012(t *testing.T) {
	files, _ := filepath.Glob("cmd/api/*.go")
	re := regexp.MustCompile(`(?m)^var (\w+) = (?:fmt\.Errorf|errors\.New)\(`)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			if name := m[1]; !strings.HasPrefix(name, "err") && !strings.HasPrefix(name, "Err") {
				t.Errorf("%s: «var %s» — staticcheck ST1012: xato oʻzgaruvchisining nomi errFoo shaklida boʻlsin (TASK.md, 1-qadam)", f, name)
			}
		}
	}
}

// 2-qadam: haftalik ishga tushish — kod oʻzgarmasa ham yangi zaifliklar eʼlon qilinadi.
func TestCISchedule(t *testing.T) {
	yml, _ := runLines(t)
	on := regexp.MustCompile(`(?ms)^on:\s*\n(.*?)^\S`).FindStringSubmatch(yml)
	if on == nil {
		t.Fatal("ci.yml'da «on:» boʻlimi topilmadi")
	}
	if !regexp.MustCompile(`(?m)^  schedule:\s*$`).MatchString(on[1]) {
		t.Fatalf("on: boʻlimida schedule yoʻq (TASK.md, 2-qadam).\n  hozir on:\n%s", on[1])
	}
	m := regexp.MustCompile(`(?m)^\s+- cron:\s*["']([^"']+)["']\s*(#.*)?$`).FindStringSubmatch(on[1])
	if m == nil {
		t.Fatalf("schedule ostida «- cron: \"…\"» qatori yoʻq (qoʻshtirnoq bilan; TASK.md, 2-qadam)")
	}
	if f := strings.Fields(m[1]); len(f) != 5 {
		t.Errorf("cron «%s»: %d maydon, kutilgan 5 (daqiqa soat kun oy hafta-kuni)", m[1], len(f))
	} else if f[4] == "*" {
		t.Errorf("cron «%s»: haftaning bitta kuni boʻlsin (masalan 1 — dushanba), hozir har kuni", m[1])
	}
}
