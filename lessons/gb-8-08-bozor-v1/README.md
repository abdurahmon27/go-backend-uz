# GB-8.08 · bozor v1 ishga tushdi: bitta soʻrov boshidan oxirigacha, release va retro

Kurs: **Go backend: noldan guru'gacha** · loyiha: **bozor** · video: YouTube'dagi "Golang backend #65"
(kanaldagi "Go backend" playlist'i) · yozma dars: [haywan.uz/lab](https://haywan.uz/lab)

> **Go versiyasi.** Modul 2 va undan keyingi darslar Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`). Sizda eskiroq Go
> boʻlsa, `go run`/`go test` birinchi marta kerakli versiyani oʻzi yuklab oladi (`go: downloading go1.27…`). Bu oddiy
> hol; `GOTOOLCHAIN=local` qoʻygan boʻlsangiz, Go'ni go.dev/dl'dan yangilang.

> **Muhim: bu laboratoriya, haqiqiy server emas.** Videoda ham, bu papkada ham internetdagi server, domen, DNS yoki bulut
> hisobi yoʻq. «Server» — GB-8.06'dagi lokal VPS oʻrinbosari: shu kompyuterdagi Debian 13 konteyneri (`lab/vps.sh`:
> systemd, SSH server, Docker), IP `203.0.113.10` ([RFC 5737](https://www.rfc-editor.org/rfc/rfc5737) hujjat oraligʻi),
> domen `bozor.test` ([RFC 6761](https://www.rfc-editor.org/rfc/rfc6761)) faqat `curl --resolve` orqali (bu yerda
> `lab/curlrc` faylida). Git tegi `v1.0.0` faqat lokal repo'da: hech qayerga push qilinmaydi, GitHub release yoʻq.

8-modulning ("serverga chiqaramiz") yakuni va kursning II qismi marrasi: **bozor v1.0.0**. Bu papka
[`gb-8-06-vps-deploy`](../gb-8-06-vps-deploy)ning `solution/`idan boshlanadi va unga
[`gb-8-07-zaxira-tiklash`](../gb-8-07-zaxira-tiklash)ning zaxira vositalarini qoʻshadi (GB-8.06 va GB-8.07 parallel
yozilgan, ikkalasi ham GB-8.04 snapshot'idan oʻsgan; bu yerda birinchi marta birga). Bu darsda:

1. **Bitta soʻrovni boshidan oxirigacha kuzatish** — `POST /orders` (login cookie bilan), har boʻgʻinning izi bilan:
   - DNS → TLS → HTTP/2: `curl -v` (`[DNS] added …`, `TLS1.3`, `issuer: CN=Caddy Local Authority`, `ALPN: server accepted h2`);
   - Caddy: access log (`deploy/Caddyfile`dagi yangi `log` qatori) — mijoz IP'si, `duration`, javobdagi `X-Request-Id`;
   - Go: shu ID bilan `logRequests` qatori (`status`, `dur`, `ip`) va 2 soniyadan keyin fondagi chek qatori (GB-8.03);
   - middleware zanjiri (`realIP → stats → requestID → logRequests → recoverPanic → cors → protectCSRF → muxErrors →
     mux → requireUser → requireJSON → createOrder`; `limitByIP` faqat `POST /login`da; `realIP` — shu darsda);
     A nomzodini kuzatishda: tashqi middleware → ServeMux → route middleware → handler → Postgres; `realIP` hali ulanmagan.
     `muxErrors` — 404 va 405; bu curl `Origin` ham, `Sec-Fetch-Site` ham yubormaydi, CSRF tekshiruvi oʻtkazadi.
   - Postgres: `log_statement = 'all'` (faqat tajriba uchun, keyin `RESET`) — bitta backend jarayonida `begin`,
     `INSERT orders`, `UPDATE products`, `INSERT order_items`, `commit`;
   - vaqtlar ichma-ich: Caddy ≈ 11 ms ⊃ Go ≈ 10.6 ms ⊃ transaction ≈ 5 ms (bitta oʻlchov, noutbukdagi ichma-ich
     Docker'da, `log_statement` yoqilgan paytda — har bir SQL qatori log'ga yozilgan; bu benchmark emas).
2. **Izda topilgan xato**: Go log'ida `"ip":"172.30.80.3"` — Caddy konteynerining manzili. `limitByIP` (GB-6.07) hamma
   mijozni bitta chelakka solardi. Tuzatish: `cmd/api/realip.go` (`realIP`, `lastForwarded`, `clientIP`) +
   `TRUSTED_PROXY` (`config.go`, `net/netip`) + serverdagi compose'da qatʼiy ichki tarmoq `172.30.80.0/24`.
3. **Release**: `CHANGELOG.md` ([Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
   [SemVer](https://semver.org/spec/v2.0.0.html)), `git tag -a v1.0.0`, `deploy.sh`da `version=$(git describe --tags --always)`
   (image tegi — hamon SHA), `/health` → `ok v1.0.0`.
4. **Retro**: kurs yopgan oltita xato (pastda, dalillar bilan) va III qism.

Kod oʻzgarishlari (`diff -ru ../gb-8-06-vps-deploy/solution .`): yangi `cmd/api/realip.go` + `realip_test.go`,
`cmd/smoke/` (vazifa), `CHANGELOG.md`, `lab/curlrc`; `config.go` (`TRUSTED_PROXY`), `main.go` (`realIP` zanjirning eng
tashqarisida), `middleware.go` (`logRequests`da `ip`), `ratelimit.go` (izoh), `deploy/Caddyfile` (`log`),
`deploy/compose.yaml` (`TRUSTED_PROXY`, `networks`), `deploy.sh` (`git describe`), `lab/vps/Dockerfile` (`jq`);
GB-8.07'dan: `cmd/tekshir/`, `zaxira.sh`, `kop.sql`, `deploy/bozor-zaxira.{service,timer}`, compose'dagi `tiklash`
servisi. Laboratoriya Postgres'i (testlar uchun) `127.0.0.1:5588` (compose loyihasi `gb808`), tiklash `5688`, API `8788`.

## Laboratoriyani koʻtarish

Kerak: Docker (VPS konteyneri `--privileged`), `ssh`, `scp`, `git`, `curl`, `jq` (ixtiyoriy). Hammasi papkaning nusxasida,
git repo ichida (`deploy.sh` versiyani git'dan oladi):

```bash
cp -r . ~/bozor-lab && cd ~/bozor-lab && rm -rf solution && git init -q && git add -A && git commit -qm "bozor: v1"
git tag -a v1.0.0 -m 'bozor v1'

ssh-keygen -t ed25519 -f lab/deploy_key -N ''                 # faqat laboratoriya uchun: kalit parolsiz
./lab/vps.sh                                                  # «VPS»: 203.0.113.10
ssh -F lab/ssh_config root@vps hostname                       # server kaliti lab/known_hosts'ga
ssh -F lab/ssh_config root@vps sh < deploy/server-tayyor.sh   # deploy foydalanuvchisi, .env (GB-8.06)
scp -F lab/ssh_config deploy/compose.yaml deploy/Caddyfile deploy/app-rol.sql deploy/yangilash.sh vps:/opt/bozor/
./deploy.sh
ssh -F lab/ssh_config vps 'cd /opt/bozor && docker compose exec -T db psql -q -v ON_ERROR_STOP=1' < seed.sql   # namunaviy katalog
ssh -F lab/ssh_config vps docker exec bozor-caddy-1 cat /data/caddy/pki/authorities/local/root.crt > lab/caddy-root.crt
curl -K lab/curlrc https://bozor.test/health                  # ok v1.0.0
```

`curl -K lab/curlrc` = `--resolve bozor.test:443:203.0.113.10 --cacert lab/caddy-root.crt` (fayldan). Serverga kirish:
`ssh -F lab/ssh_config vps`, keyin `cd /opt/bozor`. `seed.sql` parollari faylning boshida (faqat laboratoriya uchun).

Tozalash: `./lab/vps.sh down` (konteyner, uning volume'lari, tarmoq, `lab/known_hosts`), `docker rmi gb808-vps:lab`,
`docker rmi $(docker images -q bozor)` — `deploy.sh` qurgan image'lar, `rm lab/deploy_key* lab/cookie.txt`.

## Videodagi buyruqlar (haqiqiy chiqishlar)

Hammasi `_video/chiqishlar.sh` bilan shu kompyuterda qayta ishga tushirilgan (toʻliq chiqish:
[`_video/chiqishlar.txt`](_video/chiqishlar.txt); birinchi qatorida versiyalar: go1.27.4 linux/amd64, Docker Engine
29.8.1, OpenSSH 10.5p1, curl 8.22.0, jq 1.8.2. Skript `CGO_ENABLED=0` qoʻyadi; VPS — Debian 13 (`lab/vps/Dockerfile`),
serverda `postgres:18-alpine` va `caddy:2` (`deploy/compose.yaml`). curl'dagi `-v` chiqishida session tokeni `…` bilan
yashirilgan. `CHANGELOG.md` matni yozuvdan keyin tahrirlangan (`[Unreleased]` boʻlimi), shuning uchun faylda
`git diff --stat` soni boshqacha).
Skript videodagi uchta commit'ni yasaydi: **A** «bozor: v1 nomzodi» (`realIP` ulanmagan, serverda `TRUSTED_PROXY` yoʻq),
**B** «Caddy ortida mijoz IP'si (TRUSTED_PROXY)», **C** «release: v1.0.0» (`CHANGELOG.md`) + teg. Papkadagi kod — C.
SHA'lar, request ID'lar va vaqtlar sizda boshqacha boʻladi. Skriptda chiqish terminal emas, shuning uchun `curl`
progress qatorlarini ham yozgan (`chiqishlar.txt`da); terminalda ular chiqmaydi.

**Login va bitta buyurtma** (noutbukda):

```console
$ curl -K lab/curlrc -c lab/cookie.txt --json '{"email":"dilnoza@bozor.test","password":"tarvuz-osmon-qalam-ariq-27"}' https://bozor.test/login
{"id":1,"email":"dilnoza@bozor.test","role":"xaridor"}
$ curl -v -K lab/curlrc -b lab/cookie.txt --json '{"items":[{"product_id":1,"quantity":2}]}' https://bozor.test/orders
* [DNS] added bozor.test:443:203.0.113.10 to cache
…
* SSL connection using TLS1.3 / ECDHE_RSA_AES_128_GCM_SHA256
…
*   issuer: CN=Caddy Local Authority - ECC Intermediate
* ALPN: server accepted h2
* Established connection to bozor.test (203.0.113.10 port 443) from 203.0.113.1 port 35534
…
< HTTP/2 201
…
< x-request-id: XIV5CWHSX2IV44A4PC6JUAFFKB
…
{"id":43,"user_id":1,"status":"yangi","items":[{"product_id":1,"quantity":2,"unit_price":1200000}],"total":2400000}
```

`--json` — body'ni POST qiladi va `Content-Type`/`Accept` sarlavhalarini `application/json` qiladi (curl 7.82+).
`-c` cookie'ni faylga yozadi, `-b` fayldan yuboradi (GB-6.04). `-v` chiqishidagi `[HTTP/2] [1] [cookie: __Host-session=…]`
qatorida session tokeni ochiq koʻrinadi: `-v` chiqishini hech qayerga joylamang.

**Serverda** (`deploy@bozor-vps:/opt/bozor`):

```console
$ docker compose exec db psql -c "ALTER SYSTEM SET log_statement = 'all'" -c 'SELECT pg_reload_conf()'
ALTER SYSTEM
 pg_reload_conf
----------------
 t
(1 row)
$ docker compose logs --no-log-prefix caddy | grep /orders | jq '{ip: .request.client_ip, status, duration, id: .resp_headers."X-Request-Id"[0]}'
{
  "ip": "203.0.113.1",
  "status": 201,
  "duration": 0.01124572,
  "id": "XIV5CWHSX2IV44A4PC6JUAFFKB"
}
$ docker compose logs --no-log-prefix api | grep XIV5CWHSX2IV44A4PC6JUAFFKB
{"time":"2026-11-30T10:01:57.738047462Z","level":"INFO","msg":"soʻrov","request_id":"XIV5CWHSX2IV44A4PC6JUAFFKB","method":"POST","path":"/orders","status":201,"dur":10562346,"ip":"172.30.80.3"}
{"time":"2026-11-30T10:01:59.738469735Z","level":"INFO","msg":"chek yuborildi","request_id":"XIV5CWHSX2IV44A4PC6JUAFFKB","order_id":43}
$ docker compose logs --no-log-prefix db | grep -E 'begin|INSERT|UPDATE|commit'
2026-11-30 10:01:57.731 UTC [90] LOG:  statement: begin
2026-11-30 10:01:57.732 UTC [90] LOG:  execute stmtcache_e04c…: INSERT INTO orders (user_id, note) VALUES ($1, NULLIF($2, '')) RETURNING id, status
2026-11-30 10:01:57.734 UTC [90] LOG:  execute stmtcache_bbd9…: UPDATE products SET stock = stock - $1 WHERE id = $2 AND stock >= $1 RETURNING price
2026-11-30 10:01:57.735 UTC [90] LOG:  execute stmtcache_cb6f…: INSERT INTO order_items (order_id, product_id, quantity, unit_price) VALUES ($1, $2, $3, $4)
2026-11-30 10:01:57.736 UTC [90] LOG:  statement: commit
$ docker compose exec db psql -c 'ALTER SYSTEM RESET log_statement' -c 'SELECT pg_reload_conf()'
ALTER SYSTEM
 pg_reload_conf
----------------
 t
(1 row)
```

- Caddy `log` direktivasi access log'ni stderr'ga yozadi (terminal boʻlmasa — JSON). `Cookie`, `Set-Cookie`,
  `Authorization`, `Proxy-Authorization` sarlavhalari standart holda log'da yashiriladi ([Caddy: log](https://caddyserver.com/docs/caddyfile/directives/log));
  `log_credentials` global sozlamasi buni oʻchiradi — yoqmang.
- `pg_reload_conf()`dagi `t`: qayta oʻqish signali yuborildi; sozlama qoʻllanganining tasdigʻi emas. `(1 row)` — bitta natija qatori.
- Caddy'ning `duration` — HTTP ishlovi, mijozning DNS/TCP/TLS ulanishisiz, soniyada; Go'ning `dur` — nanosekundda (`time.Duration` slog JSON'da butun son).
- Go `ip` = `172.30.80.3`: **bu A commit'i** (realIP yoʻq). Shu sabab: Go TCP ulanishni Caddy'dan oladi.
- `[90]` — Postgres backend jarayonining PID'i: bitta ulanish, bitta transaction (GB-5.07). `stmtcache_…` — pgx'ning
  tayyorlangan soʻrov keshidagi nom ([pgx QueryExecMode](https://pkg.go.dev/github.com/jackc/pgx/v5#QueryExecMode)),
  Har `execute` qatoridan keyin `DETAIL:  Parameters: $1 = '1', …` qatori ham bor; `grep` ularni olmagan.
- **`log_statement = 'all'` faqat tajriba uchun**: log'ga SQL matni va **parametrlar** tushadi (email, token xeshlari…),
  har soʻrov qatori disk va log hajmini oshiradi. Ishlab turgan serverda sekin soʻrovlar uchun
  `log_min_duration_statement` (masalan 250 ms) yoki `pg_stat_statements` ishlatiladi. `log_statement` butun serverga
  (hamma baza va rollarga) taʼsir qiladi; `RESET` yangi qatorlarni toʻxtatadi, allaqachon yozilganlari konteyner
  log'ida qoladi. Postgres log'ida request ID yoʻq: soʻrovni u yerda vaqt va jarayon raqami (`[90]`) bilan topasiz;
  yuklangan serverda bu ishonchsiz — buning yechimi trace (GB-10.02, OpenTelemetry).

**Tuzatish va release** (noutbukda):

```console
$ git tag -a v1.0.0 -m 'bozor v1'
$ git log --oneline --decorate -3
aeafa74 (HEAD -> main, tag: v1.0.0) release: v1.0.0
970ce36 Caddy ortida mijoz IP'si (TRUSTED_PROXY)
fc9d1a7 bozor: v1 nomzodi
$ scp -F lab/ssh_config deploy/compose.yaml vps:/opt/bozor/    # deploy.sh faqat image yuboradi
$ ./deploy.sh
Loaded image: bozor:aeafa74
migratsiya versiyasi: 7
…
 Container bozor-api-1 Healthy
deploy: aeafa74 ishlayapti
$ curl -K lab/curlrc https://bozor.test/health
ok v1.0.0
$ curl -K lab/curlrc -s -o /dev/null -H 'X-Forwarded-For: 6.6.6.6' https://bozor.test/health
```

Serverda: `docker compose logs --no-log-prefix api | tail -1` →
`{…,"path":"/health","status":200,"dur":143284,"ip":"203.0.113.1"}`. Caddy mijozdan kelgan `X-Forwarded-*` qiymatlariga
ishonmaydi ([reverse_proxy, Defaults](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy#defaults): «the
proxy will ignore their values from incoming requests, to prevent spoofing»), `realIP` esa faqat ulanish
`TRUSTED_PROXY` tarmogʻidan kelganda va faqat **oxirgi** qiymatga qaraydi.
Bu tinch laboratoriyada oxirgi qator shu soʻrovniki; parallel trafikda javobdagi request ID bilan qidiring.

IP limiti: boshlangʻich burst 5; beshta tezkor urinishdan keyingisi token toʻlguncha 429 oladi. Har 12 soniyada bitta token toʻladi (`handlers.go`).

**Faraz: bitta boʻgʻin.** Caddy oldida yana proksi (CDN, yuk balanslagich) boʻlsa, oxirgi qiymat oʻsha proksining
manzili boʻladi, mijozniki emas. Unda: Caddy'ga `trusted_proxies` (CDN tarmoqlari) qoʻyiladi, Go tomonda esa ishonchli
manzillar roʻyxati va `X-Forwarded-For` oʻngdan chapga, ishonchli manzillarni tashlab oʻqiladi; birinchi ishonchsiz
manzil — mijoz. Roʻyxatning chap boshiga hech qachon ishonmang: uni mijoz yozadi.

**`/24` va `/32`.** `TRUSTED_PROXY: 172.30.80.0/24` ichki tarmoqdagi hamma konteynerga (db, migrate ham) ishonadi; bu
laboratoriyada qulay. Qatʼiyroq: Caddy'ga `networks: default: ipv4_address: 172.30.80.80` va
`TRUSTED_PROXY: 172.30.80.80/32`. Qatʼiy subnet serverdagi boshqa Docker tarmogʻi bilan toʻqnashmasin (`docker network
inspect`). `DATABASE_URL` paroli konteyner muhitida: `docker inspect` qila oladigan (docker guruhi, GB-8.06) uni koʻradi.

**Versiya ikki joydan.** Image tegi — commit SHA, `/health`dagi versiya — `git describe`. Teg faqat lokal boʻlsa, boshqa
klonda xuddi shu commit `v1.0.0` emas, SHA boʻlib chiqadi: deploy qiladigan mashinada `git fetch --tags`.

Tegdan keyin yana bir commit: `git describe --tags --always` → `v1.0.0-1-gec252f5` (teg, undan keyingi commit'lar soni,
`g` + SHA). Versiya raqamini siz oshirasiz (`git tag -a v1.0.1 …`).

## Retro: kurs yopgan oltita xato

Roʻyxat — shu kursda yopilgan xatolar (manbalari oʻsha darslarning README'larida); «eng koʻp» degan statistika emas.

| Xato | Qaysi dars yopdi | Dalil (shu laboratoriyada) |
|---|---|---|
| Omborda yoʻq narsani sotish (tekshirib, keyin yozish) | GB-5.07 transaction, GB-5.08 shartli `UPDATE … WHERE stock >= $1` | 3 ta oʻrik (omborda 2) → `409`, `"detail":"oʻrik: omborda 2 dona, soʻralgan 3"` (shartli UPDATE qator topmadi → transaction qaytarildi; kod: `PlaceOrder`) |
| Parolni ochiq yoki tez xesh bilan saqlash | GB-6.03 argon2id | `SELECT left(password_hash, 31) FROM users` → `$argon2id$v=19$m=47104,t=1,p=1$` |
| Secret gitda, flag'da yoki log'da | GB-8.01 config (`.env`, `LogValue`) | `"config":{"addr":":8765","db":"db:5432/bozor","trusted_proxy":"172.30.80.0/24"}` — parol yoʻq |
| Deploy'da ishlayotgan soʻrovlarni uzish | GB-8.03 graceful shutdown | `SIGTERM` → `toʻxtash boshlandi` … `toʻxtadi` (GB-8.03 videosi) |
| Health tekshiruvisiz almashtirish | GB-8.06 `up --wait` + rollback | `deploy: … sogʻlom emas, rollback` (GB-8.06 videosi) |
| Tiklab koʻrilmagan zaxira | GB-8.07 tiklash mashqi | `role "bozor" does not exist` (GB-8.07 videosi) |

Sessiya tokeni bazada ham xesh: `SELECT length(token_hash) FROM sessions` → `32` (SHA-256 bayt, GB-6.04).

## III qism

GB-8.03'dagi chek hali ham xotiradagi goroutine'da: jarayon oʻlsa (`kill -9`, xotira tugashi) chek yoʻqoladi.
Modul 9 shundan boshlanadi: [`gb-9-01-job-navbati`](../gb-9-01-job-navbati) — Postgres'da durable job va `SKIP LOCKED`;
keyin retry (backoff, jitter), idempotency key, transactional outbox, webhook, pagination, cache, backpressure.
Eslatma: `gb-9-01` papkasi GB-8.07 snapshot'idan boshlangan (bu dars bilan parallel yozilgan), shuning uchun unda
`realip.go` va `deploy/` yoʻq; ular III qism deploy darslarida qaytadi.

## Vazifa

[TASK.md](TASK.md): `cmd/smoke` — deploy'dan keyingi smoke test (versiya, `X-Request-Id` bor, uni server yasaydi, har
soʻrovniki alohida). Tekshirish: `go test ./cmd/smoke` (server ham, Postgres ham kerak emas). Javob: `solution/`.

Smoke testda jami **6 holat**: `TestSmoke`dagi 5 ssenariy va `TestSmokeStatus`dagi 503.

Toʻliq testlar (Postgres kerak): `docker compose up -d --wait db`, keyin `go test ./...`. `realip_test.go` —
`realIP`ning holatlari (proksi ortida, soxta qiymat, IPv6, zona, portsiz manzil): `go test ./cmd/api -run RealIP`.
Papka tekshiruvi:

```bash
gofmt -l . && go vet ./...
go test ./... ; echo "starter exit $?"     # cmd/smoke FAIL (TASK.md xabari), qolganlari ok
(cd solution && go test ./...)             # ok
```

## Manbalar

- Caddy: [reverse_proxy (Defaults, X-Forwarded-*)](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy#defaults),
  [log](https://caddyserver.com/docs/caddyfile/directives/log), [global options: trusted_proxies](https://caddyserver.com/docs/caddyfile/options)
- MDN: [X-Forwarded-For — Security and privacy concerns](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/X-Forwarded-For)
- Go: [net/netip](https://pkg.go.dev/net/netip), [net/http Request.RemoteAddr](https://pkg.go.dev/net/http#Request),
  [net/http/httptest](https://pkg.go.dev/net/http/httptest)
- PostgreSQL 18: [log_statement](https://www.postgresql.org/docs/18/runtime-config-logging.html#GUC-LOG-STATEMENT),
  [ALTER SYSTEM](https://www.postgresql.org/docs/18/sql-altersystem.html)
- curl: [manpage (-K, --json, -v)](https://curl.se/docs/manpage.html); RFC 7301 (ALPN); RFC 9113 (HTTP/2)
- [Semantic Versioning 2.0.0](https://semver.org/spec/v2.0.0.html), [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/),
  [git-tag](https://git-scm.com/docs/git-tag), [git-describe](https://git-scm.com/docs/git-describe)

Oldingi dars: [`gb-8-07-zaxira-tiklash`](../gb-8-07-zaxira-tiklash) · keyingi: [`gb-9-01-job-navbati`](../gb-9-01-job-navbati)
