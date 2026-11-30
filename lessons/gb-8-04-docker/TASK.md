# Vazifa · GB-8.04: `api health` — konteyner ichidagi tekshiruv

Videoda `compose.yaml`dagi `db` xizmatida `healthcheck` bor (`pg_isready`), `api`da esa yoʻq: `docker compose up --wait`
api'ni faqat «ishga tushdi» deb biladi, u soʻrovlarga javob beryaptimi — yoʻq. Odatda healthcheck `curl` yoki `wget`
bilan yoziladi, lekin distroless image'da ular ham, shell ham yoʻq. Shuning uchun tekshiruvni **binary'ning oʻzi** qiladi:
`/api health` shu konteynerdagi serverning `GET /health`ini soʻraydi va chiqish kodi bilan javob beradi.

`main` buni allaqachon ulagan (`cmd/api/main.go`: `api health` → `healthCheck(healthURL(os.Args[2:]))`, xato boʻlsa
`1` kodi), va `healthURL` tayyor: `http://127.0.0.1:PORT/health`, port serverdagidek (`-port` > `PORT` > 8765; server
`-port 9000` bilan ishlasa, tekshiruv `api health -port 9000`). `/health` faqat «HTTP server javob beryapti» degani —
bazani tekshirmaydi. Sizga ikki faylda ish qoldi.

**1-qadam.** `cmd/api/health.go`: `func healthCheck(url string) error`

```
javob 200                                   → nil
boshqa status (masalan 503)                 → xato, matnida status kodi: "status 503, kutilgan 200"
server yoʻq (ulanib boʻlmadi)               → xato
```

**2-qadam.** Javob bermaydigan server tekshiruvni osiltirib qoʻymasin: soʻrov `healthTimeout` (2 soniya) ichida tugamasa —
xato. Testlar `healthTimeout`ni 200 ms'ga qisqartiradi.

**3-qadam.** `compose.yaml`: `api` xizmatiga healthcheck qoʻshing, buyrugʻi `["CMD", "/api", "health"]`
(`db`dagi kabi `start_period`, `start_interval`, `interval` bilan):

```yaml
    healthcheck:
      test: ["CMD", "/api", "health"]
      start_period: 10s
      start_interval: 1s
      interval: 10s
```

Keyin `docker compose up -d --build --wait`
`Container gb804-api-1 Healthy` deydi, `docker compose ps` esa `(healthy)`.

**4-qadam (qoʻshimcha, 🟡).** `Dockerfile` va `.dockerignore`ni oʻchirib, videoga qaramasdan qayta yozing: ikki bosqich
(`golang:… AS build` → distroless static), `go.mod`/`go.sum` va `go mod download` koddan oldin, `CGO_ENABLED=0` va
`-trimpath`, 2-bosqichda faqat `COPY --from=build`, `USER nonroot`, `ENTRYPOINT ["/api"]`; `.dockerignore`da `.env` va
`.git`. Tekshirish: `go test ./cmd/api -run Dockerfile`, keyin `docker compose up -d --build --wait`.

`cmd/api/health_test.go` va `cmd/api/dockerfile_test.go`ni oʻzgartirmang.

**Tekshirish** (papkaning ildizida; Postgres ham, Docker ham kerak emas):

```bash
go test ./cmd/api -run Health
```

Hozir shunday yiqiladi:

```
--- FAIL: TestHealthOK (0.00s)
    health_test.go:23: server 200 «ok» qaytardi, healthCheck esa xato berdi: healthCheck hali yozilmagan
          kutilgan nil (TASK.md, 1-qadam)
--- FAIL: TestHealthStatus (0.00s)
    health_test.go:35: server 503 qaytardi, healthCheck: healthCheck hali yozilmagan
          kutilgan xato, matnida «503» (TASK.md, 1-qadam: resp.StatusCode)
--- FAIL: TestHealthCompose (0.00s)
    health_test.go:100: compose.yaml: api xizmatida healthcheck yoʻq yoki u «/api health»ni ishga tushirmaydi.
…
FAIL
```

Hammasi tugasa: `ok  github.com/abdurahmon27/bozor/cmd/api`.

Sekin `/health` namoyishi (videoda `docker compose stop`): GB-8.03'dagi vaqtincha ikki qatorni `healthHandler`ga
qoʻshing (`d, _ := time.ParseDuration(r.FormValue("sekin"))` va `time.Sleep(d)`), keyin `curl 'localhost:8784/health?sekin=3s'`
va bir soniyadan keyin `docker compose stop api`. Tekshirib boʻlgach, qatorlarni oʻchiring.

**Ishoralar**

1. GB-4.02: `&http.Client{Timeout: …}`, `client.Get(url)`; `err` faqat soʻrov bajarilmaganda (ulanish, muddat), status esa
   `resp.StatusCode`da — uni oʻzingiz `http.StatusOK` bilan solishtirasiz; `defer resp.Body.Close()`.
2. Xato matni: `fmt.Errorf("status %d, kutilgan 200", resp.StatusCode)`.
3. YAML'da `healthcheck:` `api:` ichida, `depends_on:` bilan bir xil chekinishda (4 boʻshliq).

Javob: `solution/cmd/api/health.go`, `solution/compose.yaml`.
