// GB-8.04 qoʻshimcha vazifa (TASK.md, 4-qadam): Dockerfile va .dockerignore'ni oʻzingiz qayta yozganda shu qoidalar
// tekshiriladi. Videodagi fayllar ularga allaqachon mos. Docker kerak emas: go test ./cmd/api -run Dockerfile
// Bu faylni oʻzgartirmang.
package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDockerfileRules(t *testing.T) {
	b, err := os.ReadFile("../../Dockerfile")
	if err != nil {
		t.Fatalf("Dockerfile topilmadi: %v (TASK.md, 4-qadam)", err)
	}
	var lines []string // izohsiz, boʻsh boʻlmagan qatorlar
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			lines = append(lines, l)
		}
	}
	idx := func(re string) int {
		r := regexp.MustCompile(re)
		for i, l := range lines {
			if r.MatchString(l) {
				return i
			}
		}
		return -1
	}
	var froms []int
	for i, l := range lines {
		if strings.HasPrefix(l, "FROM ") {
			froms = append(froms, i)
		}
	}
	if len(froms) != 2 {
		t.Fatalf("Dockerfile'da %d ta FROM, kutilgan 2: yigʻish va ishga tushirish bosqichlari (TASK.md, 4-qadam)", len(froms))
	}
	if !regexp.MustCompile(`^FROM golang:\S+ AS build$`).MatchString(lines[froms[0]]) {
		t.Errorf("1-bosqich: %q, kutilgan «FROM golang:… AS build»", lines[froms[0]])
	}
	mod, dl, all := idx(`^COPY go\.mod go\.sum \./?$`), idx(`^RUN go mod download$`), idx(`^COPY \. \.`)
	if mod < 0 || dl < 0 || all < 0 || !(mod < dl && dl < all) {
		t.Errorf("kesh tartibi: avval «COPY go.mod go.sum ./», keyin «RUN go mod download», keyin «COPY . .» boʻlishi kerak")
	}
	build := idx(`^RUN .*go build`)
	if build < 0 || !strings.Contains(lines[build], "CGO_ENABLED=0") || !strings.Contains(lines[build], "-trimpath") {
		t.Errorf("go build qatorida CGO_ENABLED=0 va -trimpath boʻlishi kerak (distroless static'da libc yoʻq)")
	}
	run := lines[froms[1]:]
	has := func(re string) bool {
		r := regexp.MustCompile(re)
		for _, l := range run {
			if r.MatchString(l) {
				return true
			}
		}
		return false
	}
	if !strings.Contains(lines[froms[1]], "distroless/static") {
		t.Errorf("2-bosqich: %q, kutilgan distroless static", lines[froms[1]])
	}
	if !has(`^COPY --from=build `) {
		t.Errorf("2-bosqichga faqat binary «COPY --from=build …» bilan koʻchirilsin")
	}
	if has(`^RUN `) || has(`^COPY \. `) {
		t.Errorf("2-bosqichda RUN yoki «COPY . .» boʻlmasin: u yerda faqat binary")
	}
	if !has(`^USER (nonroot|65532)`) {
		t.Errorf("2-bosqichda USER nonroot (yoki 65532) boʻlsin: server root'siz ishlaydi")
	}
	if !has(`^ENTRYPOINT \["/api"`) {
		t.Errorf("ENTRYPOINT kvadrat qavsda boʻlsin (exec shakli): distroless'da /bin/sh yoʻq")
	}

	ig, err := os.ReadFile("../../.dockerignore")
	if err != nil {
		t.Fatalf(".dockerignore topilmadi: .env image'ga tushadi (TASK.md, 4-qadam)")
	}
	for _, want := range []string{".env", ".git"} {
		if !regexp.MustCompile(`(?m)^(\*\*/)?` + regexp.QuoteMeta(want) + `\s*$`).Match(ig) {
			t.Errorf(".dockerignore'da %q yoʻq", want)
		}
	}
}
