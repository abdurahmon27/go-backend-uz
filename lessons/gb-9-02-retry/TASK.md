# Vazifa · GB-9.02: `jobs.Fail` xato sababiga qarasin

Videoda worker chekni SMS provayderiga yuboradi: bitta job ichida `retry.Policy.Do` (3 urinish, budget). Baribir xato
boʻlsa, `jobs.Fail(ctx, pool, j, err)` chaqiriladi: endi u xatoning **sababini** ham oladi.

Hozirgi `Fail` sababga qaramaydi (GB-9.01'dagi kabi):

```sql
UPDATE jobs SET status = CASE WHEN attempts >= $3 THEN 'xato' ELSE 'kutmoqda' END,
                run_at = now() + $4::interval, …        -- $4 = retryDelay = 1 daqiqa, hammasiga
```

Ikki muammo:

1. **422 (yoki notoʻgʻri payload) ham qayta urinadi** — besh marta, har safar xuddi shu javob.
2. **Bir lahzada yiqilgan job'lar bir lahzada qaytadi**: provayder 30 soniya yiqilib, 200 chek xato bilan tugasa,
   ularning hammasi aynan bir daqiqadan keyin qaytadi va provayderni yana birga bosadi — videodagi toʻlqinlar, endi
   navbat darajasida.

**Spetsifikatsiya** (`internal/jobs/jobs.go`, `func Fail(ctx context.Context, pool *pgxpool.Pool, j Job, cause error) error`)

```
doimiy xato: retry.Retryable(cause) == false (422, payload xatosi …)   → status = 'xato', darhol
vaqtinchalik xato (408, 429, 5xx*, timeout, connection refused)         → status = 'kutmoqda',
    run_at = now() + retry.Backoff(j.Attempts-1, RetryBase, RetryMax)       oynalar: 10, 20, 40, 80 s; full jitter
    Retry-After oʻqilgan qiymati (retry.RetryAfter(cause))                → kutish shu qiymatdan kam emas
j.Attempts >= MaxAttempts (oxirgi urinish)                               → status = 'xato'
job endi bu olishniki emas (status/attempts boshqa)                      → hech narsa yozilmaydi, ErrLeaseLost
```

\* Bu provayder uchun `retry.Retryable`: 500, 502, 503, 504 (501 va 505 qayta urinilmaydi).
`MaxAttempts = 5`: beshinchi xatoda job qaytmaydi, shuning uchun 10 daqiqalik `RetryMax`ga yetmaydi.
`ParseRetryAfter` soniyadagi sarlavhani 24 soatgacha kesadi; sana shaklida bu chegara yoʻq.

`Claim`, `Done`, `Enqueue`, `internal/retry` va `internal/jobs/jobs_test.go`ni oʻzgartirmang. `RetryBase` va `RetryMax`
konstantalari allaqachon bor; `retryDelay` vazifadan keyin kerak boʻlmaydi.

**Tekshirish** (papkaning ildizida; Postgres kerak):

```bash
docker compose up -d --wait db
go test ./internal/jobs
```

Hozir shunday yiqiladi:

```
--- FAIL: TestFailBackoff (0.17s)
    jobs_test.go:327: HTTP 422 bilan Fail'dan keyin status "kutmoqda"; kutilgan «xato»: doimiy xatoni qayta urinish foydasiz (retry.Retryable(cause) == false → darhol «xato»)
    jobs_test.go:347: birinchi olishdan keyingi Fail: run_at hozir + 1m0s … 1m0s; kutilgan [0, 10s) oraligʻida (retry.Backoff(j.Attempts-1, RetryBase, RetryMax))
    jobs_test.go:361: 429, Retry-After 30 daqiqa: run_at hozir + 1m0s; kutilgan kamida 30m0s (server aytgan vaqt)
    jobs_test.go:389: 3-olishdan keyin 503: status "kutmoqda", run_at hozir + 1m0s; kutilgan «kutmoqda» va [0, 40s) (retry.Backoff(2, RetryBase, RetryMax))
FAIL
```

`ok` boʻlguncha ishlang. Keyin butun papka: `go test ./...`.

**Ishoralar**

1. Avval Go'da hisoblang: `status := "kutmoqda"` va `delay := max(retry.Backoff(…), retry.RetryAfter(cause))`; doimiy xato
   yoki oxirgi urinishda `status, delay = "xato", 0`. SQL'ga ikkalasini parametr qilib bering: `SET status = $3,
   run_at = now() + $4::interval`. pgx `time.Duration`ni `interval`ga oʻzi aylantiradi (GB-9.01'dagi `lease` kabi).
2. `j.Attempts` birinchi olishda 1, `Backoff`ning `attempt`i esa noldan: `j.Attempts-1`.
3. `WHERE id = $1 AND status = 'ishlanmoqda' AND attempts = $2` va `RowsAffected() == 0 → ErrLeaseLost` qoladi.

Javob: [`solution/internal/jobs/jobs.go`](solution/internal/jobs/jobs.go).
