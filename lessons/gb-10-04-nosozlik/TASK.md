# Vazifa: tiklanishni hisobotdan tekshirish

`internal/gameday/recovery.go`dagi `RecoveryError(r loadtest.Report, maxP99MS, maxLagMS float64) error`ni yozing.
`r` — GB-10.03 hisoboti. `maxP99MS` — barcha javoblarning p99 chegarasi millisekundda;
`maxLagMS` — generator max start lag chegarasi millisekundda.

1. Ikkala chegara musbat boʻlmasa xato.
2. `loadtest.BaselineError(r, maxLagMS)` qaytargan xatoni saqlang: boʻsh reja, yoʻqolgan sample,
   success yetishmasligi, rad/transport xatosi/boshqa status va ortiqcha lag qabul qilinmasin.
3. `r.All.P99 > maxP99MS` boʻlsa sababli xato. Chegaraga tenglik qabul qilinadi.
4. Hammasi yaxshi boʻlsa nil. Testni oʻzgartirmang.

Checker `natija/gameday/{normal,live-recovery,recovery,latency}.json`dagi haqiqiy dalillarga ham shu funksiyani qoʻllaydi.
Normal/tiklanish qabul, latency rad boʻlsin. Test ichida fault qayta yuborilmaydi.

Bu production SLO emas: keyingi game daydan keyin "tiklandi" deyish qoidasidir.
Tez 503ni yaxshi percentil deb qabul qilish mumkin emas.

Tekshirish (shu papkada):

```sh
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
docker compose up -d --wait db
go test ./...
```

Starter hozir FAIL: `Tiklanish qoidasi: ... TASK.md shartlarini tekshiring`.
Baza ishlamasa test aniq ishga tushirish buyrugʻi bilan yiqiladi, skip emas.

Maslahatlar: avval limitlarni tekshiring; eski BaselineErrorni qayta yozmang; barcha statusni tekshirgach
percentilni solishtiring. Asosiy katalog/transaction kodini oʻzgartirish kerak emas.
Javob `solution/`da mustaqil modul sifatida berilgan.
