# Vazifa · GB-8.07: `compare` yoʻq jadvalni va boshqa migratsiyani ham topsin

Videoda `cmd/tekshir` ikki bazani solishtirdi: asl (`DATABASE_URL`) va tiklangan (`TIKLASH_URL`). Hozirgi `compare` faqat
**qatorlar sonini** solishtiradi. Ikki holatni u notoʻgʻri koʻrsatadi:

- **Jadval tiklangan bazada umuman yoʻq** (masalan, `-1`siz tiklash yarim yoʻlda toʻxtadi). `takeSnapshot` bunday
  jadvalni `Rows` map'iga **qoʻshmaydi**, `compare` esa `dst.Rows["orders"]` deb oʻqiydi va map'ning zero value'sini
  oladi: «`orders: asl 200002, tiklangan 0`». Bu yolgʻon: jadval boʻsh emas, u **yoʻq**.
- **Migratsiya versiyasi boshqa** (masalan, zaxira 6-migratsiyadan oldin olingan, ilova esa 7-migratsiyani kutadi).
  Qatorlar soni bir xil boʻlsa ham sxema boshqa — `compare` hozir buni umuman koʻrmaydi.

**Spetsifikatsiya** (`cmd/tekshir/main.go`, `func compare(src, dst snapshot) []string`)

Har farq — bitta qator, `tables` tartibida; migratsiya farqi **roʻyxat oxirida**:

```
jadval src.Rows'da bor, dst.Rows'da kaliti yoʻq   → "orders: tiklangan bazada yoʻq"
qatorlar soni boshqa                              → "orders: asl 200002, tiklangan 41"      (tayyor)
src.Version != dst.Version                        → "migratsiya: asl 7, tiklangan 6"
jadval src.Rows'da ham yoʻq                       → farq emas (solishtiradigan narsa yoʻq)
hammasi teng                                      → boʻsh roʻyxat (nil)
```

`run`, `takeSnapshot` va `cmd/tekshir/tekshir_test.go`ni oʻzgartirmang.

**Tekshirish** (papkaning ildizida; Postgres kerak emas):

```bash
go test ./cmd/tekshir -run Compare
```

Hozir shunday yiqiladi:

```
--- FAIL: TestCompareMissingTable (0.00s)
    tekshir_test.go:44: tiklangan bazada orders jadvali yoʻq: kutilgan ["orders: tiklangan bazada yoʻq"], compare ["orders: asl 200002, tiklangan 0"] qaytardi.
        Yoʻq jadval «0 qator» emas: dst.Rows'da kalit borligini tekshiring (v, ok := m[k], GB-2.02)
--- FAIL: TestCompareVersion (0.00s)
    tekshir_test.go:54: migratsiya 7 → 6: kutilgan ["migratsiya: asl 7, tiklangan 6"], compare [] qaytardi.
        Qatorlar soni bir xil boʻlsa ham sxema boshqa — bu ham farq (TASK.md)
--- FAIL: TestCompareOrder (0.00s)
    tekshir_test.go:70: uch farq: kutilgan ["users: tiklangan bazada yoʻq" "orders: asl 200002, tiklangan 0" "migratsiya: asl 7, tiklangan 5"] (tables tartibida, migratsiya oxirida), compare ["users: asl 3, tiklangan 0" "orders: asl 200002, tiklangan 0"] qaytardi
FAIL
```

`ok` boʻlguncha ishlang. Keyin haqiqiy bazalarda (README, «Tiklash mashqi»): tiklangan bazadan ikki jadvalni oʻchiring va
`go run ./cmd/tekshir` «`FARQ: orders: tiklangan bazada yoʻq`» deb, `1` kodi bilan chiqishini koʻring.

**Ishoralar**

1. Map'dan oʻqishning ikki qiymatli shakli (GB-2.02): `m, ok := dst.Rows[t]` — `ok` kalit bor-yoʻqligini aytadi,
   `m` esa kalit boʻlmasa ham `0`. Yoʻq kalitni `0` bilan adashtirmaslikning yagona yoʻli — `ok`.
2. Avval `src`da borligini tekshiring (`n, ok := src.Rows[t]`; yoʻq boʻlsa `continue`), keyin `dst`da.
3. Versiya — `for` siklidan **keyin**, bitta `if` bilan: shunda u roʻyxat oxiriga tushadi.

Javob: [`solution/cmd/tekshir/main.go`](solution/cmd/tekshir/main.go).
