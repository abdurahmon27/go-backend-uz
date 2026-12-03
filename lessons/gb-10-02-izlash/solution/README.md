# GB-10.02 reference solution

Go versiyasi: Go 1.27, tekshiruvda GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0. Oʻz go.mod bor.
Asosiy [README](../README.md)dagi gb1002 Postgres ishlaganida shu yerda `go test ./...` barcha testlardan oʻtadi.
`productLookup` typed ID shartidan foydalanadi. `Attach` W3C kontekstini HeaderCarrier orqali Inject qiladi. Lab skriptlari shu papkadan ham ishlaydi;
ular oldingi yugurish dalillari uchun `_video/evidence` papkasini oʻzi yaratadi.

`lab.sh header` oldidan `lab.sh tuzat`ni bajaring. `bench.sh` evidence papkasini oʻzi yaratadi.
