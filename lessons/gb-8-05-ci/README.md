# GB-8.05 · CI: har PR'da `go vet`, `go test -race` va `govulncheck`

Kurs: **Go backend: noldan guru'gacha** · loyiha: **bozor** · video: YouTube'dagi "Golang backend #62"
(kanaldagi "Go backend" playlist'i) · yozma dars: [haywan.uz/lab](https://haywan.uz/lab)

> **Go versiyasi.** Modul 2 va undan keyingi darslar Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`). Sizda eskiroq Go
> boʻlsa, `go run`/`go test` birinchi marta kerakli versiyani oʻzi yuklab oladi (`go: downloading go1.27…`). Bu oddiy
> hol; `GOTOOLCHAIN=local` qoʻygan boʻlsangiz, Go'ni go.dev/dl'dan yangilang.

8-modulning ("serverga chiqaramiz") beshinchi darsi. GB-8.04'dagi Docker image'li bozor API'siga **CI** qoʻshiladi:
`.github/workflows/ci.yml` — GitHub Actions workflow'i. Main'ga push yoki PR ochilganda, qayta ochilganda, yangi commit kelganda GitHub yangi, toza
mashina (runner) beradi va unda tartib bilan: gofmt tekshiruvi, `go vet`, Postgres bilan `go test -race`, govulncheck;
alohida job'da — `docker build`. Qadam xato bilan tugasa, job qizil, branch himoyasi qizil PR'ni merge qildirmaydi.

> **Bu papkada workflow GitHub'da ishlamaydi.** GitHub faqat repo **ildizidagi** `.github/workflows/`ni oʻqiydi; bu yerda
> u `lessons/gb-8-05-ci/` ichida. Videodagi hamma CI natijasi — workflow qadamlarining **lokal** nusxasi: `./ci-yerel.sh`
> (pastda). Oʻz repo'ngizda ishlatish: shu papkaning ichidagilarini yangi repo ildiziga koʻchiring va push qiling.

Oldingi darslar: [`gb-8-04-docker`](../gb-8-04-docker) (bu papka uning `solution/`idan boshlanadi: `Dockerfile`,
compose, `api health`) · [`gb-4-07-mutex-race`](../gb-4-07-mutex-race) (data race va
`-race`) · [`gb-3-03-jamoa-asboblari`](../gb-3-03-jamoa-asboblari) (`go vet`, staticcheck, govulncheck) ·
[`gb-7-05-mutex-channel`](../gb-7-05-mutex-channel) (`atomic.Int64`) · [`gb-5-10-buyurtma-api`](../gb-5-10-buyurtma-api)
(`pgtest`: har test — yangi sxema + hamma migratsiya) · [`git-03-github-flow`](../git-03-github-flow) (branch → PR →
review → merge) · keyingi dars: `gb-8-06` (VPS, Caddy, HTTPS).

Farqlarni koʻrish: `diff -ru ../gb-8-04-docker/solution . -x solution -x _video -x boshqa` — yangi: `.github/workflows/ci.yml`,
`ci-yerel.sh`, `cmd/api/stats.go` (+ `stats_test.go`: jamoadoshning PR'i — soʻrovlar sanagichi, `atomic.Int64`),
`ci_test.go` (vazifa tekshiruvi); oʻzgargan: `cmd/api/main.go` (`stat.count`, toʻxtashda `"requests"`),
`compose.yaml` (`gb805`, portlar 5585/8785), `internal/pgtest/pgtest.go` va `.env.example` (port 5585);
olib tashlangan: `Dockerfile.oddiy`, `boshqa/` (GB-8.04'ning taqqoslash fayllari).

## Asosiy qoidalar

```yaml
on:                                  # main'ga push; PR ochilishi, qayta ochilishi, commit
  push:
    branches: [main]
  pull_request:
permissions:
  contents: read                     # workflow token'i faqat kodni oʻqiydi
jobs:
  test:
    runs-on: ubuntu-latest           # runner: yangi VM, hozir Ubuntu 26.04 (gcc bor → -race ishlaydi)
    services:
      postgres:                      # service container: job yonida, runner'ning localhost:5432'ida
        image: postgres:18-alpine
        …
        options: >-                  # health: qadamlar baza sogʻlom boʻlgach boshlanadi
          --health-cmd pg_isready
    env:
      DATABASE_URL: postgres://bozor:bozor-ci@localhost:5432/bozor
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1  ← toʻliq SHA, teg emas
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod    # go 1.27 → mos 1.27.x
          check-latest: true         # eng yangi mos patch
          cache-dependency-path: go.sum
      - name: gofmt
        run: gofmt -l . && test -z "$(gofmt -l .)"   # format farqi oʻzi chiqish kodini oʻzgartirmaydi
      - …                            # go vet, go test -race, govulncheck (go run …@v1.10.0)
  docker:                            # alohida runner, parallel
    …
      - run: docker build -t bozor:ci .
```

| | nega |
|---|---|
| action'lar toʻliq commit SHA bilan | teg (`@v7`) boshqa commit'ga koʻchirilishi mumkin; 2025-yil martida tj-actions/changed-files buzilib, secret'lar oshkor boʻlish xavfi tugʻildi (CVE-2025-30066). GitHub: «full-length commit SHA — the only way to use an action as an immutable release» |
| `-race` CI'da | Linux'da race detector cgo'ga, ya'ni C kompilyatoriga tayanadi. Runner'da gcc bor; gcc'siz noutbukda `go: -race requires cgo` |
| Postgres service | testlar haqiqiy bazada; `pgtest` har testga yangi sxema ochib **hamma migratsiyani** qoʻllaydi — testlar ishlaganda migratsiyalar ham tekshiriladi (natija keshdan kelishi mumkin) |
| govulncheck pinned (`@v1.10.0`) | har safar bir xil tekshiruvchi; zaiflik bazasi esa har kuni yangilanadi → kod oʻzgarmasa ham qizarishi mumkin (vazifa: haftalik `schedule`) |
| branch himoyasi | qizil belgining oʻzi hech narsani toʻxtatmaydi: repo Settings → main uchun qoida → «Require status checks to pass» → `test`, `docker` |

## Ishda yana nima qoʻshiladi (videoda yoʻq)

- `actions/checkout`ga `with: persist-credentials: false` — job git push qilmasa, token `.git` sozlamasida qolmasin;
  job'larga `timeout-minutes: 15` — osilib qolgan job soatlab ishlamasin.
- gofmt qadamida nomlar bilan birga farqni ham chiqarish: `gofmt -d .`.
- Asboblar versiyasini go.mod'da saqlash: Go 1.24+ `tool` direktivasi (`go get -tool golang.org/x/vuln/cmd/govulncheck@v1.10.0`,
  keyin `go tool govulncheck ./...`) — versiya review'da go.mod/go.sum orqali koʻrinadi. Videoda `go run pkg@versiya`:
  go.mod'ga tegmaydi.
- `(cached)`: setup-go Go build keshini ham saqlaydi, shuning uchun oʻzgarmagan paketlarning test natijasi keshdan
  kelishi mumkin (`ci-yerel.sh`dagi volume'lar ham shunday). Har safar qayta ishlatish kerak boʻlsa: `go test -count=1`.

## `ci-yerel.sh` — workflow qadamlarining lokal nusxasi (GitHub emas)

```bash
./ci-yerel.sh        # test va docker job'lari
./ci-yerel.sh test   # faqat test job'i
```

Talab: Docker va internet (go.dev/dl, vuln.go.dev, modullar). Skript:

- **runner** → `buildpack-deps:resolute` konteyneri (Ubuntu 26.04, ichida gcc; GitHub'ning `ubuntu-latest`i ham 26.04);
- **checkout** → papkaning nusxasi konteynerga (`docker cp`);
- **setup-go + `check-latest: true`** → go.mod'dagi `go` qatori: `1.27` → eng soʻnggi 1.27.x, `1.27.3` → aynan shu; go.dev/dl'dan yuklanadi va
  `bozor-ci-go` volume'ida qoladi; modullar va build keshi — `bozor-ci-gomod`, `bozor-ci-gocache` volume'larida;
- **services.postgres** → shu image, env va health bilan konteyner; runner uning tarmogʻini ulashadi
  (`--network container:…`), shuning uchun `localhost:5432` — xuddi GitHub'dagidek service;
- **`run:` qatorlari** → ci.yml'dan oʻqiladi, shu tartibda `bash -e` bilan; xato qadamdan keyingilar ⏭️;
- natija: har job uchun bitta qator (✅ / ❌ / ⏭️), xato qadamning log'i uning ostida `  | ` bilan.

Cheklov: faqat shu ci.yml shakli (bir qatorli `run:`, `uses:` faqat checkout va setup-go). Tozalash:
`docker volume rm bozor-ci-go bozor-ci-gomod bozor-ci-gocache`.

Nega `act` emas: [nektos/act](https://github.com/nektos/act) 0.2.88 bilan sinaldi — act'ning job konteyneri service'ga
`localhost` orqali yetmaydi va `job.services.<id>.ports`ni toʻldirmaydi, ya'ni GitHub'da ishlaydigan workflow act'da
oʻzgartirishsiz ishlamaydi.

## Videodagi buyruqlar (haqiqiy chiqishlar)

Bosqichlar `_video/chiqishlar.sh` tartibida qayta tekshirildi (2026-11-30): go1.27.4 linux/amd64, bu kompyuterda gcc
yoʻq (`CGO_ENABLED=0`), Docker 29.8.1, govulncheck v1.10.0. Bosqichlar `_video/pr1` (jamoadoshning PR'i), `_video/pr2`
(ikkinchi commit) — vaqtinchalik nusxada, `ci_test.go`siz (u videodan keyingi vazifaning tekshiruvi); toʻliq chiqish: [`_video/chiqishlar.txt`](_video/chiqishlar.txt).

**1. Jamoadoshning noutbukida (pr1: `s.requests++`)** — hammasi ok:

```
$ go test ./...
?   	github.com/abdurahmon27/bozor	[no test files]
ok  	github.com/abdurahmon27/bozor/cmd/api	3.236s
ok  	github.com/abdurahmon27/bozor/internal/password	0.237s
?   	github.com/abdurahmon27/bozor/internal/pgtest	[no test files]
ok  	github.com/abdurahmon27/bozor/internal/store	0.569s
```

**2. Nega `-race` bu yerda ishlamaydi:**

```
$ go test -race ./cmd/api
go: -race requires cgo; enable cgo by setting CGO_ENABLED=1
$ CGO_ENABLED=1 go test -race ./cmd/api
# runtime/cgo
cgo: C compiler "gcc" not found: exec: "gcc": executable file not found in $PATH
FAIL	github.com/abdurahmon27/bozor/cmd/api [build failed]
```

**3. CI, pr1** — data race:

```
$ ./ci-yerel.sh
test: postgres:18-alpine sogʻlom · go1.27.4 (go.mod: go 1.27)
test: ✅ gofmt  ✅ go vet  ❌ go test -race  ⏭️ govulncheck
  | WARNING: DATA RACE
  | Read at 0x00c0003943f8 by goroutine 1114:
  |   github.com/abdurahmon27/bozor/cmd/api.(*stats).count.func1()
  |       /work/cmd/api/stats.go:13 +0x51
  | …
  | Previous write at 0x00c0003943f8 by goroutine 1112:
  |   github.com/abdurahmon27/bozor/cmd/api.(*stats).count.func1()
  |       /work/cmd/api/stats.go:13 +0x64
  | …
  | --- FAIL: TestCountParallel (0.00s)
  |     testing.go:1867: race detected during execution of test
  | FAIL	github.com/abdurahmon27/bozor/cmd/api	4.127s
docker: ✅ docker build
```

**4. CI, pr2** (`atomic.Int64` + `func (s stats) Requests()`) — `go vet` copylocks; `go test` buni tekshirmaydi:

```
$ ./ci-yerel.sh test
test: postgres:18-alpine sogʻlom · go1.27.4 (go.mod: go 1.27)
test: ✅ gofmt  ❌ go vet  ⏭️ go test -race  ⏭️ govulncheck
  | cmd/api/stats.go:22:9: Requests passes lock by value: github.com/abdurahmon27/bozor/cmd/api.stats contains sync/atomic.Int64 contains sync/atomic.noCopy
```

**5. CI, papkadagi kod** (`func (s *stats) Requests()`):

```
$ ./ci-yerel.sh
test: postgres:18-alpine sogʻlom · go1.27.4 (go.mod: go 1.27)
test: ✅ gofmt  ✅ go vet  ✅ go test -race  ✅ govulncheck
docker: ✅ docker build
```

**6. Kod oʻzgarmadi, go.mod'da `go 1.27.3`** — govulncheck standart kutubxonada GO-2026-6859'ni topadi (2026-11-11'da
eʼlon qilingan; undan oldin xuddi shu kod yashil edi):

```
$ ./ci-yerel.sh test
test: postgres:18-alpine sogʻlom · go1.27.3 (go.mod: go 1.27.3)
test: ✅ gofmt  ✅ go vet  ✅ go test -race  ❌ govulncheck
  | Vulnerability #1: GO-2026-6859
  |     HTTP/1 server crash due to MaxBytesReader header race in net/http
  |   More info: https://pkg.go.dev/vuln/GO-2026-6859
  |   Standard library
  |     Found in: net/http@go1.27.3
  |     Fixed in: net/http@go1.27.4
  |     Example traces found:
  |       …
  |       #7: cmd/api/main.go:113:40: api.run calls http.Server.ListenAndServe
  |       …   (jami 36 ta trace)
  | Your code is affected by 1 vulnerability from the Go standard library.
  | …
  | exit status 3
```

`go 1.27` qaytarilgach: `test: ✅ gofmt  ✅ go vet  ✅ go test -race  ✅ govulncheck` (setup-go → go1.27.4).

**7. Keng tarqalgan xato: `gofmt -l` format farqi uchun 0 bilan chiqadi** (stats.go'da bir qator boʻshliqlar bilan surilgan). Sintaksis xatosida esa 2 bilan chiqadi:

```
$ gofmt -l .; echo $?
cmd/api/stats.go
0
$ test -z "$(gofmt -l .)"; echo $?
1
```

## Papka

```
gb-8-05-ci/
  .github/workflows/ci.yml    workflow: test (gofmt, vet, -race + Postgres, govulncheck) va docker job'lari
  ci-yerel.sh                 workflow qadamlarining lokal nusxasi (Docker), GitHub emas
  ci_test.go                  vazifa tekshiruvi (Postgres'siz): go test . -run CI
  cmd/api/stats.go            soʻrovlar sanagichi: atomic.Int64, pointer receiver
  cmd/api/stats_test.go       TestCount, TestCountParallel (50 ta parallel soʻrov)
  cmd/api/…, internal/…       GB-8.04'dagi API (testlar — haqiqiy Postgres'da, pgtest)
  Dockerfile, compose.yaml    GB-8.04 (compose loyihasi gb805: Postgres 127.0.0.1:5585, api 127.0.0.1:8785)
  solution/                   javob (oʻz go.mod'i bilan, alohida ishlaydi)
  _video/                     pr1/, pr2/ (PR bosqichlari), chiqishlar.sh → chiqishlar.txt
```

Testlar (Postgres kerak boʻlganlari uchun):

```bash
docker compose up -d --wait db
go test ./...
docker compose down -v
```

## Vazifa

[TASK.md](TASK.md): `ci.yml`ga staticcheck qadami (aniq versiya), u topgan haqiqiy topilmani tuzatish va haftalik
`schedule`. Tekshirish: `go test . -run CI`. Javob: [`solution/`](solution/).

## Manbalar

- GitHub Docs: [Workflow syntax](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax)
  (`on`, `permissions`, `jobs`, `runs-on`, `steps`, `uses`, `run`, `with`, `env`, `services`; default shell `bash -e {0}`;
  job'lar standart holda parallel), [Events: `schedule`](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule),
  [Controlling permissions for GITHUB_TOKEN](https://docs.github.com/en/actions/writing-workflows/choosing-what-your-workflow-does/controlling-permissions-for-github_token),
  [Security hardening: using third-party actions](https://docs.github.com/en/actions/security-for-github-actions/security-guides/security-hardening-for-github-actions#using-third-party-actions)
  (toʻliq SHA), [Creating PostgreSQL service containers](https://docs.github.com/en/actions/tutorials/use-containerized-services/create-postgresql-service-containers)
  (health options, runner'da `localhost`), [Require status checks before merging](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches#require-status-checks-before-merging)
- [actions/runner-images](https://github.com/actions/runner-images) — `ubuntu-latest` = Ubuntu 26.04 (gcc 15.2.0, Go 1.27.4
  keshda; image 20261122.9.1)
- [actions/setup-go v7.1.0](https://github.com/actions/setup-go/tree/v7.1.0) — `go-version-file`, kesh standart holda
  yoqiq, kalit go.mod'dan (v6+), `cache-dependency-path`; [actions/checkout v7.0.1](https://github.com/actions/checkout/releases/tag/v7.0.1)
- CISA: [tj-actions/changed-files (CVE-2025-30066)](https://www.cisa.gov/news-events/alerts/2025/03/18/supply-chain-compromise-third-party-tj-actionschanged-files-cve-2025-30066-and-reviewdogaction)
- Go: [Data Race Detector — Requirements](https://go.dev/doc/articles/race_detector#Requirements) (cgo, Linux'da C
  kompilyator), [Go 1.20: cgo C kompilyator yoʻq boʻlsa oʻchadi](https://go.dev/doc/go1.20#cgo), `go help test` (vet'ning
  11 tekshiruvi), [copylock analyzer](https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/copylock),
  [`sync/atomic.Int64`](https://pkg.go.dev/sync/atomic#Int64), [`go run pkg@version`](https://pkg.go.dev/cmd/go#hdr-Compile_and_run_Go_program),
  [gofmt](https://pkg.go.dev/cmd/gofmt)
- Go vulnerability management: [go.dev/doc/security/vuln](https://go.dev/doc/security/vuln/),
  [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck), [GO-2026-6859](https://pkg.go.dev/vuln/GO-2026-6859)
- [staticcheck](https://staticcheck.dev/docs/checks/#ST1012) — ST1012 (vazifa)
- Bash: [Command Substitution](https://www.gnu.org/software/bash/manual/bash.html#Command-Substitution), `test -z`
