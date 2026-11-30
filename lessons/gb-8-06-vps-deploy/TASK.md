# Vazifa · GB-8.06: `/health` — readiness (baza ham javob beryaptimi)

Videoda deploy'ning taqdirini health check hal qildi: `yangilash.sh` yangi versiyani `docker compose up --wait` bilan
ishga tushiradi, compose esa konteyner ichida `/api health`ni (GB-8.04) ishga tushirib, u `GET /health`dan 200 olishini
kutadi. Buzuq versiya ishga tushmay yiqildi — compose uni `unhealthy` deb koʻrdi, rollback boʻldi.

Lekin hozirgi `/health` faqat **liveness**ni tekshiradi: «jarayon tirik va HTTP'ga javob beryapti». Ishga tushishda baza `Ping` bilan tekshiriladi. Lekin keyin baza uzilsa ham
(Postgres toʻxtagan, tarmoq uzilgan) `/health` `ok` deydi. Shunda deploy ishlamaydigan versiyani sogʻlom deb
qoldiradi. Kerakli narsa — **readiness**: «bu nusxa soʻrovlarni bajara oladimi?» Bozor bazasiz hech narsa bajarolmaydi.

`cmd/api/ready.go`da hamma narsa ulangan: `newMux` `GET /health`ga `readyHandler(st)`ni beradi, `*store.Store`da `Ping`
metodi bor (`pinger` interfeysiga mos), `readyTimeout = time.Second`. Faqat `readyHandler`ning ichi yozilmagan: u hozir
bazaga qaramay `ok <versiya>` yozadi.

**1-qadam.** `readyHandler(db pinger)`:

```
db.Ping(...) → nil          → 200, javob matni avvalgidek: "ok <versiya>" (fmt.Fprintln(w, "ok", version))
db.Ping(...) → xato         → 503 Service Unavailable, matnda "ok" ham, xatoning oʻzi ham yoʻq
```

Xatoning matnini mijozga bermang (GB-6.02): pgx'ning ulanish xatosida foydalanuvchi nomi, host va port boʻladi. Uni
log'ga yozing: `loggerFrom(r.Context()).Error(…)` (GB-8.02).

**2-qadam.** Osilib qolgan baza `/health`ni ham osiltirmasin: `Ping`ga `readyTimeout`li context bering
(`context.WithTimeout(r.Context(), readyTimeout)`, `defer cancel()` — GB-7.03). Muddat tugasa `Ping` xato qaytaradi → 503.
Testlar `readyTimeout`ni 200 ms'ga qisqartiradi.

`cmd/api/ready_test.go`ni oʻzgartirmang.

**Tekshirish** (papkaning ildizida; Postgres ham, Docker ham kerak emas):

```bash
go test ./cmd/api -run Ready
```

Hozir (boshlangʻich kodda) shunday yiqiladi:

```
--- FAIL: TestReadyDBDown (0.00s)
    ready_test.go:51: baza ishlamayapti, /health esa 200 «ok dev» qaytardi: kutilgan 503 Service Unavailable — deploy buzuq versiyani sogʻlom deb oʻylamasin (TASK.md, 1-qadam)
```

Hammasi `ok` boʻlsa — vazifa bajarildi. Keyin butun papka: `go test ./...` (Postgres testlari uchun avval
`docker compose up -d --wait db`).

**Maslahatlar**

1. `http.Error(w, "…", http.StatusServiceUnavailable)` statusni ham, matnni ham yozadi (GB-4.03). Undan keyin `return`.
2. `Ping`ni `r.Context()`ning oʻzi bilan emas, undan yasalgan muddatli context bilan chaqiring: mijoz uzilsa ham, muddat
   tugasa ham `Ping` qaytadi.
3. Testdagi soxta baza — `pingFunc`: `Ping` shu funksiyani chaqiradi. Interfeys (GB-2.07) aynan shuning uchun: handler
   `*store.Store`ni emas, «`Ping` qila oladigan narsa»ni kutadi.

**Qoʻshimcha (🟡, test tekshirmaydi).** Laboratoriya serverini README boʻyicha oʻzingiz koʻtaring va videodagi yoʻlni
takrorlang: kalit → server → birinchi deploy → HTTPS → buzuq versiya → rollback. Keyin vazifadagi readiness bilan
yangi versiyani deploy qiling va serverda `docker compose stop db` qiling: keyingi health check'lar muvaffaqiyatsiz boʻlgach `docker compose ps` api'ni
`(unhealthy)` deb koʻrsatadi (interval, urinishlar va timeout'ga bogʻliq), `curl … /health` — 503. Oxirida: `./lab/vps.sh down`.
