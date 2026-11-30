# GB-8.04 · Docker: Go servis uchun multi-stage image

Kurs: **Go backend: noldan guru'gacha** · loyiha: **bozor** · video: YouTube'dagi "Golang backend #61"
(kanaldagi "Go backend" playlist'i) · yozma dars: [haywan.uz/lab](https://haywan.uz/lab)

> **Go versiyasi.** Modul 2 va undan keyingi darslar Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`). Sizda eskiroq Go
> boʻlsa, `go run`/`go test` birinchi marta kerakli versiyani oʻzi yuklab oladi (`go: downloading go1.27…`). Bu oddiy
> hol; `GOTOOLCHAIN=local` qoʻygan boʻlsangiz, Go'ni go.dev/dl'dan yangilang. Docker image'idagi Go — `golang:1.27`
> (yozilgan paytda 1.27.4), xostingizdagi Go'ga bogʻliq emas.

8-modulning ("serverga chiqaramiz") toʻrtinchi darsi. GB-8.03'dagi bozor API'si (config, slog, graceful shutdown) endi
Docker image'da ishlaydi:

1. `Dockerfile.oddiy` — bitta bosqich, `golang:1.27` ustida: **1.1 GB**; `docker history`: `go build` qatlami 218 MB
   (binary 16 MB + modullar 63 MB + build keshi 142 MB), qolgani golang image'i (Go, gcc, Debian). `.dockerignore`siz
   `.env` (Postgres paroli bilan) image'ning `/src/.env` faylida turadi.
2. `.dockerignore` — `.env`, `.git`, `/api` build context'ga tushmaydi. Docker `.gitignore`ni oʻqimaydi.
3. Kesh: `COPY . .` dan keyin `go build` boʻlsa, kodda bitta qator oʻzgarganda hamma modul qayta yuklanadi. Shuning uchun
   `COPY go.mod go.sum ./` + `RUN go mod download` alohida qatlam: kod oʻzgarsa ham `CACHED`.
4. `Dockerfile` — multi-stage: 1-bosqich `golang:1.27 AS build` (`CGO_ENABLED=0`, `-trimpath`, `-ldflags="-s -w"`),
   2-bosqich `gcr.io/distroless/static-debian13:nonroot` (`COPY --from=build /api /api`, `USER nonroot:nonroot`,
   `ENTRYPOINT ["/api"]`): **13.9 MB**, server UID 65532 bilan ishlaydi.
5. `compose.yaml` — `db` (Postgres 18, `healthcheck: pg_isready`) va `api` (`build: .`, `DATABASE_URL`da host `db`,
   `depends_on: condition: service_healthy`, `stop_grace_period: 10s`). `docker compose stop api` sekin soʻrovni tugatib
   toʻxtaydi (~2.6 s, `Exited (0)`).

Oldingi darslar: [`gb-8-03-graceful-shutdown`](../gb-8-03-graceful-shutdown) (bu papka uning `solution/`idan boshlanadi:
`shutdownTimeout` 8 s, sekin `/health` namoyishi) · [`gb-8-01-config`](../gb-8-01-config) (`PORT`, `HOST`, `DATABASE_URL`,
`.env`) · [`gb-5-02-postgres-compose`](../gb-5-02-postgres-compose) (compose, volume, ports) ·
[`gb-4-02-http-client`](../gb-4-02-http-client) (`http.Client{Timeout}` — vazifa uchun) · keyingi dars: `gb-8-05` (CI).
Farqlarni koʻrish: `diff -ru ../gb-8-03-graceful-shutdown/solution .` — yangi `Dockerfile`, `Dockerfile.oddiy`,
`.dockerignore`, `boshqa/`, `cmd/api/health.go`, `cmd/api/health_test.go`; oʻzgargan `compose.yaml` (api xizmati),
`cmd/api/main.go` (`api health`), port `5583` → `5584`. `buyurtma.sh` bu papkada yoʻq (GB-8.03 namoyishi).

## Dockerfile

```dockerfile
# 1-bosqich: yigʻish. Go kompilyatori faqat shu bosqichda.
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api ./cmd/api

# 2-bosqich: ishga tushirish. Faqat binary; root emas.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /api /api
USER nonroot:nonroot
ENTRYPOINT ["/api"]
```

| qator | nima qiladi |
|---|---|
| `AS build` | bosqichga nom; `COPY --from=build` va `docker build --target build` shu nomni ishlatadi |
| `COPY go.mod go.sum ./` + `go mod download` | modullar alohida qatlamda: oldingi qadamlar va `go.mod`/`go.sum` oʻzgarmasa — `CACHED` |
| `CGO_ENABLED=0` | cgo oʻchiq: binary libc'ga bogʻlanmaydi. `golang` image'ida gcc bor, shuning uchun cgo **standart holda yoqiq** |
| `-trimpath` | manba fayl yoʻllaridan mahalliy prefikslar chiqariladi (oddiy build'da uy papkasi yoʻli 1001 marta, `-trimpath` bilan 0) |
| `-ldflags="-s -w"` | `-s` belgilar jadvali va debug maʼlumotini tashlaydi (`-w` ham unga kiradi): 16 748 019 → 11 485 344 bayt; panic'dagi `fayl:qator` qoladi |
| `static-debian13:nonroot` | shell yoʻq, paket menejeri yoʻq, libc yoʻq; bor: CA sertifikatlar, `/etc/passwd` (root, nonroot 65532, nobody), `/tmp`, tzdata |
| `USER nonroot:nonroot` | `:nonroot` tegi buni allaqachon qiladi; ochiq yozilgani — Dockerfile'ni oʻqiganga koʻrinadi |
| `ENTRYPOINT ["/api"]` | exec shakli: `/api` konteynerdagi 1-jarayon, `SIGTERM` unga boradi. Qavssiz (`ENTRYPOINT /api`) Docker uni `/bin/sh -c` ichiga oʻraydi — distroless'da `sh` yoʻq, konteyner ishga tushmaydi |

### distroless yoki scratch?

| | distroless static | scratch |
|---|---|---|
| hajm (bozor bilan) | 13.9 MB | 11.5 MB |
| CA sertifikatlar (tashqi HTTPS) | bor (`/etc/ssl/certs`) | yoʻq — qoʻlda koʻchirish |
| vaqt zonalari (`time.LoadLocation`) | bor (`/usr/share/zoneinfo`) | yoʻq — `time/tzdata` yoki qoʻlda |
| `/etc/passwd`, `USER nonroot` | bor | yoʻq: `USER nonroot` → `unable to find user nonroot`; faqat raqam (`USER 65532:65532`) |
| shell | yoʻq | yoʻq |

bozor hozir tashqi HTTPS soʻrov yubormaydi, lekin ikki megabayt uchun sertifikat va vaqt zonalarini qoʻlda boshqarish
arzimaydi: **distroless**. scratch varianti: [`boshqa/Dockerfile.scratch`](boshqa/Dockerfile.scratch). Raqam faqat foydalanuvchi nomini qidirishni chetlab oʻtadi; API ishga tushishi uchun DATABASE_URL va ishlayotgan baza ham kerak.

## compose.yaml (api)

```yaml
  api:
    build: .
    environment:
      DATABASE_URL: postgres://bozor:${POSTGRES_PASSWORD:-bozor-lab}@db:5432/bozor
    ports:
      - "127.0.0.1:8784:8765"
    depends_on:
      db:
        condition: service_healthy
    stop_grace_period: 10s
```

- `db:5432` — compose tarmogʻida xizmat nomi shu xizmatning manzili; konteyner ichida `localhost` konteynerning oʻzi.
- `${POSTGRES_PASSWORD:-bozor-lab}` — compose qiymatni shell muhitidan yoki papkadagi `.env`dan oladi, boʻlmasa standart.
- `HOST` qoʻyilmagan: server konteynerning hamma manzillarida tinglaydi (GB-8.01). `HOST=127.0.0.1` boʻlsa, xostdan
  `-p`/`ports` orqali ulanib boʻlmaydi.
- `stop_grace_period` (standart 10 s): `docker compose stop` `SIGTERM`dan keyin shuncha vaqt ichida tugamagan jarayonga `SIGKILL` yuboradi.
  `shutdownTimeout` (8 s) undan qisqa boʻlishi shart — aks holda to'xtash yarmida kesiladi.
- Migratsiyalar konteynerdan emas, xostdan `goose up` bilan (GB-5.06); deploy paytidagi migratsiya — GB-8.06.
- `db` konteyneriga faqat `seed.sql` ulanadi (`./seed.sql:/lab/seed.sql:ro`): papkani butunlay ulasangiz, `.env` ham
  Postgres konteyneri ichida koʻrinadi.
- `bozor-lab` standart paroli — faqat shu laboratoriya uchun, ataylab ochiq (GB-8.01). Serverda standart qiymat
  qoʻyilmaydi: `${POSTGRES_PASSWORD:?POSTGRES_PASSWORD qoʻyilmagan}` — oʻzgaruvchi boʻlmasa compose darhol xato beradi (GB-8.06).
- Healthcheck yoʻq `api` uchun `up --wait` faqat konteyner ishlayotganini kutadi; HTTP javobini `curl` tekshiradi.
- `db` tekshiruvi ilk muvaffaqiyatgacha (koʻpi bilan `start_period: 30s`) har soniyada; keyin har `interval: 10s`.
- `api` healthcheck'i (vazifa) faqat «HTTP server javob beryapti» degani: `/health` bazaga murojaat qilmaydi. Server
  Postgres'siz ishga tushmaydi (startda `Ping`), lekin keyin baza yiqilsa, `/health` buni bilmaydi.

**Keyingi qadamlar (bu darsda yoʻq).** Kubernetes'ning `runAsNonRoot` tekshiruvi foydalanuvchi **raqamini** talab qiladi:
u yerda `USER 65532:65532` yoziladi (GB-12). Productionda image teglari digest bilan qotiriladi
(`golang:1.27@sha256:…`), compose'da `read_only: true`, `cap_drop: [ALL]`, `security_opt: [no-new-privileges:true]`
(OWASP Docker Cheat Sheet, RULE #3, #4, #8) — GB-8.06.
- `.dockerignore`dagi `.env` faqat ildizdagi faylni chiqaradi; ichki papkalarda ham `.env` boʻlsa, `**/.env` yozing.

## Videodagi buyruqlar (haqiqiy chiqishlar)

Hammasi `_video/chiqishlar.sh` bilan shu kompyuterda qayta ishga tushirilgan (toʻliq chiqish: `_video/chiqishlar.txt`):
go1.27.4 linux/amd64, Docker Engine 29.8.1 (overlay2), Docker Compose 5.4.0, `golang:1.27` = 1.27.4 (Debian 13 trixie,
gcc 14.2.0), `gcr.io/distroless/static-debian13:nonroot`, `postgres:18-alpine`, 12 yadroli Linux, tez internet. Vaqtlar
(soniyalar) sizda boshqacha boʻladi; `docker images`dagi DISK USAGE — diskdagi ochilgan hajm.

```console
$ docker build --progress=plain -t bozor:oddiy -f Dockerfile.oddiy .
#8 [4/4] RUN go build -o /api ./cmd/api
#8 0.163 go: downloading golang.org/x/time v0.16.0
…                                                  (9 ta modul)
#8 DONE 12.8s
$ docker images bozor
bozor:oddiy   …   1.1GB
$ docker run --rm bozor:oddiy cat /src/.env         # .dockerignore'siz
PORT=8765
DATABASE_URL=postgres://bozor:bozor-lab@localhost:5584/bozor
$ docker build -q -t bozor:oddiy -f Dockerfile.oddiy . && docker run --rm bozor:oddiy cat /src/.env   # .dockerignore bilan
cat: /src/.env: No such file or directory

$ echo '// kesh sinovi' >> cmd/api/handlers.go && docker build --progress=plain -t bozor:distroless .
#10 [build 4/6] RUN go mod download
#10 CACHED
#12 [build 6/6] RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api ./cmd/api
#12 DONE 10.0s
$ docker images bozor
bozor:distroless   …   13.9MB
bozor:oddiy        …    1.1GB
bozor:scratch      …   11.5MB

$ docker build -q -t bozor:scratch -f boshqa/Dockerfile.scratch-xato . && docker run --rm bozor:scratch
docker: Error response from daemon: unable to find user nonroot: no matching entries in passwd file
$ docker build -q -t bozor:cgo -f boshqa/Dockerfile.cgo . && docker run --rm bozor:cgo
exec /api: no such file or directory
$ docker build -q --target build -t bozor:cgo-build -f boshqa/Dockerfile.cgo . && docker run --rm bozor:cgo-build ldd /api
	libc.so.6 => /lib/x86_64-linux-gnu/libc.so.6 (…)
	/lib64/ld-linux-x86-64.so.2 (…)

$ docker compose up -d --build --wait
 Container gb804-db-1 Healthy
 Container gb804-api-1 Started
$ docker compose top api
SERVICE  …  UID    …  CMD
api      …  65532  …  /api
$ curl -sS 'localhost:8784/health?sekin=3s' &  sleep 1;  time docker compose stop api
ok
real	0m2.609s
$ docker compose ps -a api --format '{{.Name}} {{.Status}}'
gb804-api-1 Exited (0) Less than a second ago
```

Sekin `/health` (`?sekin=3s`) — GB-8.03'dagi vaqtincha namoyish qatorlari; skript ularni faqat 7-bosqichda qoʻshadi,
papkadagi kodda ular yoʻq.

**Haqiqiy maʼlumot bilan** (videoda yoʻq): `docker compose up -d --wait`, keyin xostdan
`GOOSE_DRIVER=postgres GOOSE_DBSTRING=postgres://bozor:bozor-lab@localhost:5584/bozor GOOSE_MIGRATION_DIR=migrations goose up`,
`docker compose exec db psql -f /lab/seed.sql`, `curl -s localhost:8784/products` → olma, non, choy, oʻrik.

**Chuqurroq: build keshi build'lar orasida.** Qatlam keshi modullarni saqlaydi, lekin `go build` har safar paketlarni
noldan kompilyatsiya qiladi (bizda 8–12 s). BuildKit'ning kesh mount'i Go'ning build keshini build'lar orasida saqlaydi:

```dockerfile
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api ./cmd/api
```

Bir qator oʻzgargandan keyin `go build` qadami **~1 s** (0.6–1.2 s) (oʻlchov `_video/chiqishlar.txt` §9). Kesh image'ga tushmaydi;
CI'da (GB-8.05) u runner'lar orasida saqlanmasa, foydasi yoʻq.

## Papka

```
gb-8-04-docker/
  Dockerfile                multi-stage: golang:1.27 → distroless static nonroot
  Dockerfile.oddiy          bitta bosqich (videoning boshi, 1.1 GB)
  .dockerignore             .env, .git, /api
  boshqa/Dockerfile.scratch scratch varianti (USER raqam bilan)
  boshqa/Dockerfile.cgo     XATO varianti: CGO_ENABLED=0 yoʻq → exec /api: no such file or directory
  boshqa/Dockerfile.scratch-xato  XATO varianti: scratch + USER nonroot → unable to find user nonroot
  boshqa/Dockerfile.shell   XATO varianti: ENTRYPOINT /api (shell shakli) → stat /bin/sh: no such file or directory
  compose.yaml              db (Postgres 18, 127.0.0.1:5584, healthcheck) + api (build: ., 127.0.0.1:8784)
  cmd/api/health.go         healthURL, healthCheck — VAZIFA
  cmd/api/health_test.go    vazifa tekshiruvi: go test ./cmd/api -run Health (Postgres va Docker'siz)
  cmd/api/dockerfile_test.go qoʻshimcha vazifa: Dockerfile va .dockerignore qoidalari (go test ./cmd/api -run Dockerfile)
  cmd/api/…                 GB-8.03'dagi API (config, slog, graceful shutdown, testlar — haqiqiy Postgres'da)
  solution/                 javob (oʻz go.mod'i bilan, alohida ishlaydi)
  _video/                   chiqishlar.sh → chiqishlar.txt
```

## Vazifa

[`TASK.md`](TASK.md): `api health` — distroless'da curl yoʻq, shuning uchun konteyner ichidagi tekshiruvni binary'ning
oʻzi qiladi; `compose.yaml`dagi `api`ga:

```yaml
    healthcheck:
      test: ["CMD", "/api", "health"]
```

Tekshirish:
`go test ./cmd/api -run Health` (Postgres kerak emas); butun papka: `docker compose up -d --wait db && go test ./...`.
Tozalash: `docker compose down -v --rmi local`.

## Manbalar

- Docker Docs: [Multi-stage builds](https://docs.docker.com/build/building/multi-stage/),
  [Build cache](https://docs.docker.com/build/cache/) va [cache invalidation](https://docs.docker.com/build/cache/invalidation/)
  («if a layer changes, all other layers that come after it are also affected»),
  [Build context, .dockerignore](https://docs.docker.com/build/concepts/context/#dockerignore-files),
  [Dockerfile reference](https://docs.docker.com/reference/dockerfile/) (`USER`, `ENTRYPOINT` exec/shell shakli),
  [Image layers](https://docs.docker.com/get-started/docker-concepts/building-images/understanding-image-layers/),
  [docker buildx build](https://docs.docker.com/reference/cli/docker/buildx/build/) (`-t`, `-f`, `-q`, `--progress`, `--target`),
  [Cache mounts](https://docs.docker.com/build/cache/optimize/#use-cache-mounts)
- Docker Compose: [services reference](https://docs.docker.com/reference/compose-file/services/) (`healthcheck`,
  `depends_on` `condition: service_healthy`, `stop_grace_period` standart 10 s),
  [Networking in Compose](https://docs.docker.com/compose/how-tos/networking/),
  [Variable interpolation](https://docs.docker.com/compose/how-tos/environment-variables/variable-interpolation/),
  [docker compose up](https://docs.docker.com/reference/cli/docker/compose/up/) (`--build`, `--wait`),
  [docker compose stop](https://docs.docker.com/reference/cli/docker/compose/stop/), [docker compose top](https://docs.docker.com/reference/cli/docker/compose/top/)
- [GoogleContainerTools/distroless README](https://github.com/GoogleContainerTools/distroless/blob/main/README.md) va
  [base/README](https://github.com/GoogleContainerTools/distroless/blob/main/base/README.md) (static: ca-certificates,
  `/etc/passwd` root/nonroot/nobody, `/tmp`, tzdata; glibc yoʻq; `:nonroot` teglari)
- Go: [cmd/cgo](https://pkg.go.dev/cmd/cgo) (cgo native build'da standart yoqiq, C kompilyatori topilmasa oʻchadi),
  [net: Name Resolution](https://pkg.go.dev/net#hdr-Name_Resolution), [cmd/go build flags](https://pkg.go.dev/cmd/go#hdr-Compile_packages_and_dependencies)
  (`-trimpath`, `-ldflags`), [cmd/link](https://pkg.go.dev/cmd/link) (`-s`, `-w`), [time/tzdata](https://pkg.go.dev/time/tzdata)
- [OWASP Docker Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Docker_Security_Cheat_Sheet.html) —
  RULE #2: Set a user (root'siz konteyner)
- [Docker Hub: golang](https://hub.docker.com/_/golang) (Debian asosidagi image, gcc bilan)
