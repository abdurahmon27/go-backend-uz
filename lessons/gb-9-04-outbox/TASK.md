# Vazifa · GB-9.04: bitta buyurtmaning event'lari tartib bilan ketsin

Videoda relay (`outbox.Relay.Once`) outbox'dan yuborilmagan event'larni `Claim` bilan oladi:

```sql
SELECT id, order_id, type, payload, created_at FROM outbox
WHERE sent_at IS NULL
ORDER BY id LIMIT $1
FOR UPDATE SKIP LOCKED
```

Bitta buyurtmaning bir nechta event'i boʻlishi mumkin: `order.created` (`PlaceOrder`), keyin manzil oʻzgarsa
`order.note_changed` (`UpdateNote`). Yetkazish servisi ularni **yaratilgan tartibda** olishi kerak: `note_changed`
oldin kelsa, uning `UPDATE deliveries …` hali yoʻq qatorni qidiradi va yangi manzil yoʻqoladi.

Hozirgi `Claim` bu tartibni buzadi:

1. **Bitta relay**: buyurtma 41'ning event 1 va event 2'si bitta batch'da keladi. Event 1'ning POST'i xato bersa,
   `Once` toʻxtaydi (`break`) — bu yaxshi. Lekin ikki relay boʻlsa:
2. **Ikki relay**: A event 1'ni oldi (qulfladi), POST sekin. B `SKIP LOCKED` bilan event 1'ni oʻtkazib yuboradi va
   event 2'ni oladi — B uni A'dan oldin yuboradi.

**Spetsifikatsiya** (`internal/outbox/outbox.go`, `func Claim(ctx context.Context, tx pgx.Tx, n int) ([]Claimed, error)`)

```
event faqat shu buyurtmaning undan oldingi (id kichik) event'lari HAMMASI yuborilgan boʻlsa olinadi
  (oldingisi boshqa relay'da qulflangan boʻlsa ham — u hali sent_at IS NULL)
event 1 (buyurtma 41) · event 2 (41) · event 3 (42), hech biri qulflanmagan   → Claim(10) = [1 3]
A event 1'ni qulfladi (ochiq transaction'da)                                   → B'ning Claim(10) = [3]
event 1 yuborildi (sent_at bor)                                                → Claim(10) = [2 3]
```

Qolgan hammasi oʻzgarmaydi: `sent_at IS NULL`, `ORDER BY id LIMIT $1`, `FOR UPDATE SKIP LOCKED`, qaytadigan ustunlar.
`Relay.Once`, `Add`, `Cleanup` va `internal/outbox/outbox_test.go`ni oʻzgartirmang.

**Tekshirish** (papkaning ildizida; Postgres kerak):

```bash
docker compose up -d --wait db
go test ./internal/outbox
```

Hozir shunday yiqiladi:

```
--- FAIL: TestClaimOrder (0.09s)
    outbox_test.go:113: bitta relay: Claim [1 2 3] qaytardi, kutilgan [1 3]: event 2 (buyurtma 41) event 1 yuborilmaguncha olinmasligi kerak — aks holda tartib buziladi (TASK.md)
FAIL
```

`ok` boʻlguncha ishlang. Keyin butun papka: `go test ./...`.

**Ishoralar**

1. `NOT EXISTS (SELECT 1 FROM … WHERE …)`: ichki `SELECT` hech qator topmasa, shart rost. Ichki soʻrovda ham
   `outbox` jadvali: unga boshqa nom bering (`FROM outbox prev`), tashqisiga ham (`FROM outbox o`) — shunda
   `prev.order_id = o.order_id` qaysi qator qaysi ekanini aytadi.
2. «Oldingi va hali yuborilmagan»: `prev.id < o.id AND prev.sent_at IS NULL`.
3. Nega bu ikki relay holatida ham ishlaydi: A'ning transaction'i hali COMMIT qilmagan, demak B uchun event 1'ning
   `sent_at`i hali `NULL` (Read Committed: B faqat COMMIT boʻlgan oʻzgarishni koʻradi, GB-5.08).

Javob: [`solution/internal/outbox/outbox.go`](solution/internal/outbox/outbox.go).
