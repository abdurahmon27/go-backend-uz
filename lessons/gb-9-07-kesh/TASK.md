# Vazifa: narx yozilgach keshni bekor qilish

`internal/catalog/service.go` dagi `ChangePrice` ichida `Repo.UpdatePrice` muvaffaqiyatli
qaytgach `s.Invalidate(ctx, id)` chaqiring. Xato qaytsa keshga tegmang. Mavjud `Delete`
ham shu tartibni ishlatadi. Boshqa fayl yoki testni oʻzgartirish shart emas.

Tekshirish (shu papkada):

```sh
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
docker compose up -d --wait db redis
go test ./...
```

Hozir `TestChangePriceInvalidates` «narx commit boʻlgach kesh oʻchirilsin» bilan yiqiladi.
Tayyor boʻlganda barcha paketlar `ok` beradi. Postgres/Redis ishlamasa, test uni qanday yoqishni aytadi.

1. `UpdatePrice` bitta SQLni implicit transactionda bajaradi: muvaffaqiyatli qaytishi commitdan keyin.
2. `Invalidate` `Key(id)` uchun `DEL` qiladi; mijoz uzilsa ham alohida muddat bilan urinadi.
3. `DEL`ni yozuvdan oldin koʻchirmang: boshqa reader eski qiymatni qayta yozishi mumkin.

Vazifa kechikkan SET poygasini yoʻqotmaydi. `TestLateFillIsStillPossible` shu qolgan holatni
tekshiradi; qisqa TTL uni chegaralaydi. `solution/` javobni beradi.

Tozalash: `docker compose down -v` — faqat `gb907-cache` loyihasi resurslari.
