# Vazifa: ishonchsiz baselineʼni rad eting

`internal/loadtest/baseline_task.go`dagi `BaselineError(r Report, limitMS float64) error`ni yozing.
Bu funksiyaga generatorning **baseline** (nosozlik kiritilmagan) hisobotini beramiz.
Stall/shed tajribasining kutilgan xatolarini baseline deb qabul qilmaymiz.

`nil` faqat quyidagilarning **hammasi** toʻgʻri boʻlganda qaytsin:

1. `r.Scheduled > 0` va `r.Completed == r.Scheduled` — reja yoʻqolmagan.
2. `r.Success == r.Completed`, `r.Rejected == 0`, `r.Errors == 0`, `r.Other == 0` — barcha javoblar 2xx.
3. `r.Lag.Max <= limitMS` — generator belgilangan start kechikishi chegarasiga ulgurgan.

Aks holda sababni aytadigan boʻsh boʻlmagan `error` qaytaring. `limitMS` — millisekunddagi ruxsat etilgan
chegara, manfiy boʻlmagan qiymat; testlar shu shart bilan chaqiradi. Limitga **teng** lag qabul qilinadi.
P99 kichik boʻlgani yoʻqolgan yoki rad etilgan ishni oqlamaydi.

`Report` maydonlari `internal/loadtest/load.go`da; `Lag.Max` ham millisekundda.
Generator kodini va testlarni oʻzgartirmang. Hozir starter ataylab barcha reportlarni qabul qilib testdan yiqiladi.

## Hisobotni tekshirish

`internal/loadtest/testdata/baseline.json` haqiqiy `natija/baseline-a-1.json` yugurishining oʻzgarmas fixture xulosasidir. Funksiyangiz shu hisobotni 10 ms start lag chegarasida
qabul qilishi, 1 ms chegarasida esa rad etishi kerak: bu testda tekshiriladi. Natija papkasidagi ish hisobotini qayta yaratishni ham mashq qiling:
`./yuk.sh baseline` barcha A/B takrorlarni bajarib `natija/baseline.csv`ni yangilaydi. Natijani oldingi jadval bilan
solishtiring; muhitni va barcha takrorlarni yozing. Boshqa mashinada README boʻyicha SERVER_CORE/CLIENT_COREni belgilang.
Vazifaning avtomatik tekshiruvi qayta oʻlchovdagi raqamga tenglik talab qilmaydi: testlar saqlangan fixture bilan ishlaydi.

## Tekshirish

Shu papkada:

```sh
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
docker compose up -d --wait db
go test ./...
```

Toʻliq snapshot eski Postgres testlarini ham saqlaydi. Faqat vazifa testini tez tekshirish:

```sh
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test ./internal/loadtest
```

Hammasi `ok` boʻlguncha davom eting. Starter xabari:
`yoʻqolgan soʻrov: baseline qabul qilinmasligi kerak; sababli xato qaytaring`.
Oxirida aynan shu loyiha resurslarini tozalang: `docker compose down -v`.

## Uch ishora

- Har qoida uchun alohida `if` va sababli `fmt.Errorf` qulay; kerakli `fmt` importini qoʻshing.
- `Rejected`, `Errors`, `Other`ni latency taqsimotidan taxmin qilmang — ular aniq sanalgan.
- `>` bilan `>=` farqiga eʼtibor bering; chegara qiymatini ham test tekshiradi.

`solution/` shu papkaning mustaqil reference javobi. U starter bilan bir xil testlarni ishlatadi.
