# Vazifa · GB-8.08: deploy'dan keyingi smoke test

Videoda bitta soʻrovni `curl`dan Postgres'gacha kuzatdik va bozor v1.0.0'ni chiqardik. Har deploy'dan keyin ham tashqaridan,
Caddy orqali, bir necha soniyalik tekshiruv kerak: **smoke test**. U «ishlayaptimi?» degan savolga emas, «aynan kutilgan
versiya ishlayaptimi va soʻrovlarni kuzatib boʻladimi?» degan savolga javob beradi.

`cmd/smoke` tayyor dastur: `main.go` flag'larni oʻqiydi va HTTP client yasaydi (`-resolve` — `curl --resolve` kabi,
`-cacert` — `curl --cacert` kabi), keyin `smoke.go`dagi `check`ni chaqiradi. `health` bitta `GET /health` yuboradi va
javobdagi `X-Request-Id`ni qaytaradi. Hozir `check` faqat status 200'ni tekshiradi.

**1-qadam.** `health`da javob matnini tekshiring: boʻsh joy va qator oxiridan tozalangan matn aynan `ok <want>` boʻlsin
(`strings.TrimSpace`). Boʻlmasa, xato: matnida kutilgan qiymat boʻlsin, masalan `/health: "ok 5ff81d5", kutilgan "ok v1.0.0"`.
Javob body'sini `io.ReadAll(io.LimitReader(resp.Body, 1024))` bilan oʻqing: begona server cheksiz javob bera olmasin.

**2-qadam.** `check`da: birinchi javobda `X-Request-Id` boʻlmasa — xato (matnida `X-Request-Id` soʻzi boʻlsin).

**3-qadam.** Ikkinchi soʻrov `spoofID` bilan (`health(ctx, c, base, want, spoofID)`). Javobdagi ID:
- boʻsh boʻlsa — xato;
- `spoofID`ning oʻzi boʻlsa — xato: server mijoz yuborgan ID'ni qaytaryapti (bozor ID'ni oʻzi yasaydi, GB-8.02);
- birinchi javobdagi ID bilan bir xil boʻlsa — xato: har soʻrovniki alohida boʻlishi kerak.

Har uch xato matnida `X-Request-Id` soʻzi boʻlsin. Hammasi joyida boʻlsa — `nil`.

**Tekshirish** (server, Docker va Postgres kerak emas — test har holat uchun `httptest` serveri ishga tushiradi):

```bash
go test ./cmd/smoke
```

Hozir 4 ta holat yiqiladi, masalan:

```
--- FAIL: TestSmoke/eski_versiya_ishlayapti
    smoke_test.go:66: eski versiya ishlayapti: check xato qaytarmadi — 1-qadam: javob matni aynan «ok <want>» boʻlsin (TASK.md)
```

Hammasi `ok` boʻlganda vazifa bajarildi. `smoke_test.go`ni oʻzgartirmang.

**Ishlab turgan stack'da** (README'dagi laboratoriya koʻtarilgan boʻlsa):

```bash
go run ./cmd/smoke -resolve 203.0.113.10 -cacert lab/caddy-root.crt -version v1.0.0   # smoke: ok v1.0.0
```

## Maslahatlar

1. `resp.Header.Get("X-Request-Id")` — sarlavha yoʻq boʻlsa `""`.
2. `switch id2 { case "": … case spoofID: … case id1: … }` — uchta shartni bitta `switch`da tekshirish qulay.
3. `fmt.Errorf("… %q …", got)` — `%q` qiymatni qoʻshtirnoqda chiqaradi: boʻsh satr ham koʻrinadi.

## Qoʻshimcha (ixtiyoriy, test yoʻq)

`deploy.sh` oxiriga smoke qoʻshing: deploy'dan keyin `go run ./cmd/smoke … -version "$version"` ishlasin, xato boʻlsa
skript 1 kodi bilan chiqsin. Bu yangilash.sh'ning health check'idan farqli: tekshiruv **tashqaridan**, Caddy va TLS orqali.

Javob: `solution/cmd/smoke/smoke.go`.
