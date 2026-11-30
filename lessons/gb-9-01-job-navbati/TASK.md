# Vazifa · GB-9.01: `Done` boshqa olishga oʻtgan job uchun eski natijani yozmasin

Videoda worker job'ni `jobs.Claim` bilan oladi: status `ishlanmoqda`, `locked_at = now()`, `attempts` bittaga ortadi.
Worker oʻlsa yoki osilib qolsa, **lease** tugagach job boshqa worker'ga oʻtadi (`attempts` yana ortadi).

Hozirgi `Done` esa faqat `id` boʻyicha yozadi:

```sql
UPDATE jobs SET status = 'bajarildi' WHERE id = $1
```

Muammo: A job'ni oldi (`attempts = 1`) va osilib qoldi. Lease tugadi, job B'ga oʻtdi (`attempts = 2`), B hali ishlayapti.
Endi A uygʻonib `Done` chaqiradi — va B'ning job'ini «bajarildi» deb yozib qoʻyadi. B hali tugatmagan ish bajarilgan
hisoblanadi; B xato bilan tugasa ham job qaytib kelmaydi.

**Spetsifikatsiya** (`internal/jobs/jobs.go`, `func Done(ctx context.Context, pool *pgxpool.Pool, j Job) error`)

```
job hali shu olishniki (status 'ishlanmoqda', attempts = j.Attempts)  → status = 'bajarildi', nil
lease tugab, job boshqa worker'ga oʻtgan (attempts boshqa)            → hech narsa yozilmaydi, ErrLeaseLost
job allaqachon «bajarildi»                                           → hech narsa yozilmaydi, ErrLeaseLost
```

Lease oʻtgan, lekin job qayta olinmagan boʻlsa, `Done` qabul qilinadi: tekshiruv vaqtni emas, olish belgisini solishtiradi.

`Claim`, `Enqueue`, `Fail` va `internal/jobs/jobs_test.go`ni oʻzgartirmang.

**Tekshirish** (papkaning ildizida; Postgres kerak):

```bash
docker compose up -d --wait db
go test ./internal/jobs
```

Hozir shunday yiqiladi:

```
--- FAIL: TestDoneLeaseLost (0.12s)
    jobs_test.go:228: A'ning lease'i tugagan, job B'da: Done(A) = <nil>; kutilgan jobs.ErrLeaseLost.
        Done faqat job hali shu olishniki boʻlsa yozsin: WHERE'ga status = 'ishlanmoqda' va attempts = $2 (TASK.md)
    jobs_test.go:232: Done(A)'dan keyin job: status "bajarildi", locked_by "B"; kutilgan «ishlanmoqda», «B» — B hali ishlayapti
    jobs_test.go:241: ikkinchi Done(B) = <nil>; kutilgan ErrLeaseLost: bajarilgan job'ni qayta belgilab boʻlmaydi
FAIL
```

`ok` boʻlguncha ishlang. Keyin butun papka: `go test ./...`.

**Ishoralar**

1. Har `Claim` `attempts`ni oshiradi, shuning uchun `(id, attempts)` juftligi bitta olishning belgisi: A'da `attempts = 1`,
   B'da `2`. `WHERE id = $1 AND status = 'ishlanmoqda' AND attempts = $2`.
2. `pool.Exec` qaytargan `pgconn.CommandTag`ning `RowsAffected()`i (GB-5.08): `0` — shart bajarilmadi, demak job endi
   bu olishniki emas → `ErrLeaseLost`.
3. Xuddi shu naqsh `Fail`da bor — qarab chiqing.

Javob: [`solution/internal/jobs/jobs.go`](solution/internal/jobs/jobs.go).
