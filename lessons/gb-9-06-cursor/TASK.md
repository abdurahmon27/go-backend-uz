# Vazifa · GB-9.06: GET /orders ham keyset bilan

Videoda admin roʻyxati `GET /admin/orders` OFFSET'siz sahifalandi: tartib `(created_at, id)`, chegara — oldingi
sahifaning oxirgi qatori, mijozga esa versiyali base64url belgi (`internal/cursor`) va tayyor `next`/`prev` havolalar.

Endi xaridorning oʻz roʻyxati — `GET /orders` (GB-6.08: faqat session egasining buyurtmalari). Hozir u hamma
buyurtmani bitta JSON massivda qaytaradi. Uni xuddi shu usulda sahifalang.

**1-qadam — store** (`internal/store/page.go`, `UserOrdersPage`). `OrdersPage`dagi uchta soʻrov, faqat oldida tenglik
sharti va parametrlar bittaga suriladi:

```sql
SELECT id, user_id, status, created_at FROM orders
WHERE user_id = $1 AND (created_at, id) < ($2, $3)
ORDER BY created_at DESC, id DESC
LIMIT $4
```

Qolgan ikkitasi (`OrdersPage`dagi `firstPageSQL` va `prevPageSQL`ning oʻzi, faqat `user_id` sharti bilan):

```sql
-- birinchi sahifa (cursor yoʻq): chegara yoʻq
SELECT id, user_id, status, created_at FROM orders
WHERE user_id = $1
ORDER BY created_at DESC, id DESC
LIMIT $2

-- oldingi sahifa (c.Prev): chegaradan yangiroqlar, chegaraga eng yaqini birinchi; keyin slices.Reverse(rows)
SELECT id, user_id, status, created_at FROM orders
WHERE user_id = $1 AND (created_at, id) > ($2, $3)
ORDER BY created_at, id
LIMIT $4
```

`limit+1` qator oʻqing: ortiqchasi bor boʻlsa, `more = true` va u
qaytarilmaydi. Begona buyurtma hech qaysi sahifaga tushmasin: egasi SQL shartida (GB-6.06), cursor esa faqat joyni
bildiradi.

**2-qadam — handler** (`cmd/api/handlers.go`, `listOrders`). `allOrders`dagidek: `pageParams(r)` (xato → `writeError`,
400), `a.st.UserOrdersPage(r.Context(), currentUser(r).ID, c, limit)` (`currentUser(r)` — session egasi, GB-6.04/6.06;
hozirgi `listOrders` ham uni ishlatadi), javob —
`newOrderPage("/orders", rows, more, c, limit)`. Javob shakli: `{"items":[…],"next":"/orders?limit=…&cursor=…"}`.

**3-qadam — index** (`migrations/00013_….sql`, goose). Soʻrov endi `user_id` boʻyicha tenglik va `(created_at, id)`
boʻyicha tartib: index ham shu tartibda boʻlsin — avval `user_id`, keyin `created_at`, `id`. GB-6.06'dagi
`orders_user_id_idx` (faqat `user_id`) endi ortiqcha: yangi index'ning boshi aynan u. `Down` qismida ikkalasini
qaytaring.

`internal/cursor`, `OrdersPage`, `pageParams`, `newOrderPage` va `*_test.go` fayllarni oʻzgartirmang.

**Tekshirish** (papkaning ildizida, Postgres koʻtarilgan holda):

```bash
docker compose up -d --wait db
go test ./...
```

Hozir shunday yiqiladi (qisqartirilgan):

```
--- FAIL: TestMyOrders (0.17s)
    royxat_test.go:56: javob sahifa emas: [{"id":41,"user_id":1,"status":"yangi","total":3600000}]
          kutilgan {"items":[…],"next":…,"prev":…} (GB-9.06; items boʻsh boʻlsa ham [] — null emas). GET /orders: TASK.md, 2-qadam
FAIL	github.com/abdurahmon27/bozor/cmd/api
--- FAIL: TestUserOrdersPage (0.14s)
    page_test.go:110: UserOrdersPage(Dilnoza, birinchi sahifa): UserOrdersPage hali yozilmagan (TASK.md) — TASK.md, 1-qadam
--- FAIL: TestUserOrdersIndex (0.25s)
    page_test.go:168: orders'da (user_id, created_at, id) index yoʻq — TASK.md, 3-qadam: migrations/00013_….sql
    page_test.go:172: faqat (user_id) index hamon bor: yangi index'ning boshi aynan u, eskisi ortiqcha — TASK.md, 3-qadam (DROP INDEX)
FAIL	github.com/abdurahmon27/bozor/internal/store
```

Hammasi `ok` boʻlguncha ishlang.

**Oʻlchab koʻring (ixtiyoriy, test tekshirmaydi).** Videodagi 2 mln buyurtma bilan (`buyurtmalar.sql`, egasi 1 yoki 2)
psql'da `EXPLAIN (ANALYZE, BUFFERS, COSTS OFF)` bilan Dilnozaning (`user_id = 1`) chuqur sahifasini soʻrang:
yangi index bilan rejada `Index Scan Backward using orders_user_created_id_idx` va `Index Cond`da ham `user_id`, ham
`ROW(created_at, id)` boʻlishi, `rows` esa limit+1 (masalan, 21) boʻlishi kerak (tekshirilgan: tranzaksiyada index yaratib, `ROLLBACK` bilan).

**Ishoralar**

1. `UserOrdersPage` — `OrdersPage`ning nusxasi: `switch` (cursor yoʻq / `c.Prev` / qolgani), har birida `s.orderRows(ctx,
   sql, userID, …, limit+1)`. Parametrlar raqami: `$1` — `userID`, `$2`, `$3` — chegara, `$4` — `limit+1`.
2. Test sahifa chegarasini ataylab bir xil vaqtli buyurtmalar orasiga tushiradi (har soniyada uchta). Tartibda `id`
   boʻlmasa yoki `WHERE`da faqat `created_at < $2` boʻlsa, qator tushib qoladi — videodagi 41-buyurtmadek.
3. Index nomi ixtiyoriy (masalan, `orders_user_created_id_idx`); test ustunlar tartibini tekshiradi:
   `USING btree (user_id, created_at, id)`. Migratsiya fayli `-- +goose Up` va `-- +goose Down` bilan (GB-5.06).

Javob: [`solution/`](solution/) — `internal/store/page.go`, `cmd/api/handlers.go`,
`migrations/00013_orders_user_page.sql`.
