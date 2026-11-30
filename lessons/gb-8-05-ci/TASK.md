# Vazifa · GB-8.05: staticcheck qadami va haftalik tekshiruv

Videodagi `.github/workflows/ci.yml` har push va pull request'da gofmt, `go vet`, Postgres bilan `go test -race`,
govulncheck va `docker build`ni bajaradi. Ikki narsa yetishmaydi:

- **staticcheck** (GB-3.03): `go vet` topmaydigan xatolarni topadi. Uni ham CI'ga qoʻshamiz. Birinchi ishga
  tushirishda u bozor kodida bitta **haqiqiy** topilma beradi: uni tuzatish ham vazifaning bir qismi.
- **haftalik ishga tushish**: videoda koʻrdingiz, kod oʻzgarmasa ham yangi zaiflik eʼlon qilinadi (GO-2026-6859).
  Workflow faqat push va PR'da ishlasa, buni keyingi PR'gacha bilmaysiz.

**Nima qilish kerak**

1. `.github/workflows/ci.yml`, `test` job'i: `go vet` qadamidan keyin, `go test -race`dan oldin yangi qadam:
   nomi `staticcheck`, buyrugʻi — staticcheck'ni **aniq versiyada** `go run` bilan ishga tushirish
   (videodagi govulncheck qadami kabi; versiya: `2026.2.2` — staticcheck reliz nomi, Go moduli sifatida `v0.8.2`;
   GB-3.03'dagi bilan bir xil):

   ```yaml
         - name: staticcheck
           run: go run honnef.co/go/tools/cmd/staticcheck@2026.2.2 ./...
   ```

   Keyin workflow'ni lokal ishga tushiring (Docker kerak; Postgres va runner konteynerlarini skriptning oʻzi koʻtaradi):

   ```bash
   ./ci-yerel.sh test
   ```

   staticcheck qadami qizil boʻladi: log'da fayl, qator va tekshiruv nomi bor (`ST…`). Topilmani tuzating:
   `staticcheck -explain <nom>` (yoki `go run honnef.co/go/tools/cmd/staticcheck@2026.2.2 -explain <nom>`) qoidani
   tushuntiradi. Qayta `./ci-yerel.sh test` — hamma qadam ✅ boʻlguncha.

2. `on:` boʻlimiga `schedule` qoʻshing: workflow **haftasiga bir marta** ham ishlasin (masalan, dushanba 03:00 UTC).
   Format — cron qatori, qoʻshtirnoq ichida, beshta maydon: `daqiqa soat oy-kuni oy hafta-kuni`
   (`*` — har qanday; hafta kuni: 0 — yakshanba, 1 — dushanba …):

   ```yaml
     schedule:
       - cron: "…"
   ```

`ci_test.go`ni oʻzgartirmang. U bozor'ning ildiz paketida, shuning uchun `./ci-yerel.sh`dagi `go test -race ./...`
qadami ham uni ishga tushiradi: vazifa tugamaguncha u qadam ham `TestCI…` xatolari bilan qizil boʻladi.

**Tekshirish** (papkaning ildizida; Postgres, Docker va internet kerak emas)

```bash
go test . -run CI
```

Hozir shunday yiqiladi (qisqartirilgan):

```
--- FAIL: TestCIStaticcheck (0.00s)
    ci_test.go:65: ci.yml'da staticcheck qadami yoʻq (TASK.md, 1-qadam).
          kutilgan: run: go run honnef.co/go/tools/cmd/staticcheck@2026.2.2 ./...
--- FAIL: TestCIStaticcheckST1012 (0.00s)
    ci_test.go:87: cmd/api/log_test.go: «var leak» — staticcheck ST1012: …
--- FAIL: TestCISchedule (0.00s)
    ci_test.go:101: on: boʻlimida schedule yoʻq (TASK.md, 2-qadam).
FAIL
```

`ok` boʻlguncha ishlang. Keyin butun papka (Postgres bilan) va workflow'ning lokal nusxasi:

```bash
docker compose up -d --wait
go test ./...
./ci-yerel.sh          # test va docker job'lari: hammasi ✅
docker compose down -v
```

**Maslahatlar**

- `go run paket@versiya` paketni shu versiyada yuklab, oʻrnatmasdan ishga tushiradi. `@latest` yozmang: ertaga boshqa
  versiya ishlaydi va CI sizning kodingiz oʻzgarmasa ham qizarishi mumkin.
- ST1012 — xato qiymati saqlanadigan paket darajasidagi oʻzgaruvchining nomi: `errFoo` (Go'dagi odat; `io.EOF` kabi
  eksport qilinadigan istisnolar ham bor). Nomni oʻzgartirsangiz, uni ishlatgan joylar ham oʻzgaradi.
- `cron` UTC vaqtida ishlaydi. GitHub jadvaldagi ishni yuklama koʻp paytda kechiktirishi mumkin, va public repo'da
  60 kun faollik boʻlmasa jadval oʻchiriladi (GitHub Docs, `schedule`).

Javob: [`solution/.github/workflows/ci.yml`](solution/.github/workflows/ci.yml) va
[`solution/cmd/api/log_test.go`](solution/cmd/api/log_test.go). Tekshirish: `cd solution && go test . -run CI`.
