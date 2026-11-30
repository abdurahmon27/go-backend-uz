# GB-8.06 · VPS'ga deploy: systemd yoki Docker, Caddy va HTTPS

Kurs: **Go backend: noldan guru'gacha** · loyiha: **bozor** · video: YouTube'dagi "Golang backend #63"
(kanaldagi "Go backend" playlist'i) · yozma dars: [haywan.uz/lab](https://haywan.uz/lab)

> **Go versiyasi.** Modul 2 va undan keyingi darslar Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`). Sizda eskiroq Go
> boʻlsa, `go run`/`go test` birinchi marta kerakli versiyani oʻzi yuklab oladi (`go: downloading go1.27…`). Bu oddiy
> hol; `GOTOOLCHAIN=local` qoʻygan boʻlsangiz, Go'ni go.dev/dl'dan yangilang.

> **Muhim: bu laboratoriya, haqiqiy server emas.** Videoda ham, bu papkada ham internetdagi server, domen, DNS yoki bulut
> hisobi yoʻq. «VPS» — shu kompyuterdagi Debian 13 konteyneri (`lab/vps.sh`: ichida systemd, SSH server, Docker),
> IP manzili `203.0.113.10` — hujjatlar uchun ajratilgan oraliq ([RFC 5737](https://www.rfc-editor.org/rfc/rfc5737)),
> internetda yoʻq. Domen `bozor.test` (`.test` — [RFC 6761](https://www.rfc-editor.org/rfc/rfc6761) boʻyicha sinov uchun
> ajratilgan) faqat `curl --resolve` orqali: noutbukning `/etc/hosts` va `~/.ssh`iga tegilmaydi (`ssh -F lab/ssh_config`).
> Haqiqiy VPS'da nima boshqacha — pastda, «Haqiqiy serverda».

8-modulning ("serverga chiqaramiz") oltinchi darsi. Bu papka [`gb-8-05-ci`](../gb-8-05-ci)ning `solution/`idan boshlanadi.
Bu darsda:

1. **SSH kalit** (`ssh-keygen -t ed25519`), `lab/ssh_config` (`StrictHostKeyChecking accept-new`), birinchi kirish root
   boʻlib;
2. **serverni tayyorlash** (`deploy/server-tayyor.sh`, root, bir marta): `deploy` foydalanuvchisi (docker guruhida),
   root va parol bilan kirish oʻchiq, `/opt/bozor`, `.env` (0600, parollar **serverda** `openssl rand` bilan yaratiladi);
3. **ikki variant**: binary + systemd (`deploy/bozor.service`, namuna) yoki GB-8.04 image + compose — **compose
   tanlandi** (CI bilan bir Dockerfile, image lokal quriladi; Postgres va Caddy bitta faylda; eski image serverda → rollback);
4. **serverdagi compose** (`deploy/compose.yaml`): `image: bozor:${TAG}`, `restart: unless-stopped`, tashqarida faqat
   Caddy (80, 443), db va api'da `ports` yoʻq;
5. **Caddy** (`deploy/Caddyfile`): `reverse_proxy api:8765`, laboratoriyada `tls internal` (Caddy'ning lokal CA'si),
   HTTP → HTTPS yoʻnaltirish (308) va HSTS sarlavhasi;
6. **ilova uchun oddiy rol** (`deploy/app-rol.sql`): `bozor_app` faqat SELECT/INSERT/UPDATE/DELETE; jadvallar egasi
   `bozor`, uning paroli db init va migratsiyaga;
7. **`api migrate`** (`cmd/api/migrate.go`): migratsiyalar binary ichida (goose, `go:embed`), Postgres sessiya qulfi
   bilan; serverda compose'ning `migrate` servisi;
8. **deploy**: `deploy.sh` (noutbukda: image teg = commit SHA, `docker save | ssh … docker load`) va
   `deploy/yangilash.sh` (serverda: migratsiya → `up --wait` → health check → `.env`dagi TAG yangilanadi yoki rollback);
9. **buzuq versiya**: yangi sozlama (`SMS_TOKEN`) serverdagi `.env`da yoʻq → konteyner ishga tushmay yiqildi →
   `unhealthy` → rollback; sayt eski versiyada qoldi.

Kod oʻzgarishlari (`diff -ru ../gb-8-05-ci/solution .`): `cmd/api/migrate.go` (yangi), `cmd/api/ready.go` +
`ready_test.go` (vazifa), `main.go` (`api migrate`, `version`, log'da versiya), `handlers.go` (`GET /health` →
`readyHandler(st)`, javobda versiya), `internal/store/store.go` (`Ping`), `migrate.go` (`NewProvider(db, opts...)`),
`Dockerfile` (`ARG VERSION` + `-X main.version=${VERSION}`), `.dockerignore`/`.gitignore` (`lab/`, `deploy/`, kalitlar),
yangi `deploy.sh`, `deploy/`, `lab/`, `_video/`. Laboratoriya Postgres'i (testlar uchun) boshqa portda: `127.0.0.1:5586`,
compose loyihasi `gb806` — `compose.yaml`, `.env.example`, `internal/pgtest/pgtest.go`da faqat port va nom oʻzgargan.

## Laboratoriyani koʻtarish (videodagi tartibda)

Kerak: Docker (konteyner `--privileged` ishlaydi: ichidagi systemd va Docker uchun), `ssh`, `scp`, `git`, `curl`. Birinchi
`lab/vps.sh` Debian paketlari va Docker'ni yuklaydi (bir necha daqiqa). Buyruqlar shu papkaning nusxasida, git
repo ichida (`deploy.sh` versiya nomini commit'dan oladi):

```bash
cp -r . ~/bozor-lab && cd ~/bozor-lab && git init -q && git add -A && git commit -qm "bozor: serverga tayyor"

ssh-keygen -t ed25519 -f lab/deploy_key -N ''           # -N '': kalit paroli yoʻq — faqat laboratoriya uchun
./lab/vps.sh                                            # «VPS»: 203.0.113.10, root'da sizning ochiq kalitingiz
ssh -F lab/ssh_config root@vps hostname                 # birinchi kirish: server kaliti lab/known_hosts'ga
ssh -F lab/ssh_config root@vps sh < deploy/server-tayyor.sh
ssh -F lab/ssh_config vps id                            # endi deploy: groups=…(docker)
ssh -F lab/ssh_config root@vps hostname                 # Permission denied (publickey)
scp -F lab/ssh_config deploy/compose.yaml deploy/Caddyfile deploy/app-rol.sql deploy/yangilash.sh vps:/opt/bozor/

./deploy.sh                                             # birinchi deploy
ssh -F lab/ssh_config vps docker exec bozor-caddy-1 cat /data/caddy/pki/authorities/local/root.crt > lab/caddy-root.crt
curl --resolve bozor.test:443:203.0.113.10 --cacert lab/caddy-root.crt https://bozor.test/health   # ok <commit>
```

Serverga kirish: `ssh -F lab/ssh_config vps`, keyin `cd /opt/bozor` (`docker compose ps`, `docker compose logs api`, `ss -tln`).

Deploy paytida saytni kuzatish (videodagi `lab/kodlar.txt`; ikkinchi terminalda, `Ctrl+C` bilan toʻxtatiladi):

```bash
while :; do curl -s --resolve bozor.test:443:203.0.113.10 --cacert lab/caddy-root.crt -o /dev/null \
  -w '%{http_code}\n' --max-time 2 https://bozor.test/health; sleep 0.2; done > lab/kodlar.txt
uniq -c lab/kodlar.txt                                  # ketma-ket bir xil kodlarni sanaydi
```

Tozalash: `./lab/vps.sh down` (konteyner, uning ikki volume'i, tarmoq, `lab/known_hosts`), keyin
`docker rmi $(docker images -q bozor)` — `deploy.sh` noutbukda qurgan image'lar — va `rm lab/deploy_key*`.

## Videodagi buyruqlar (haqiqiy chiqishlar)

Hammasi `_video/chiqishlar.sh` bilan shu kompyuterda qayta ishga tushirilgan (toʻliq chiqish:
[`_video/chiqishlar.txt`](_video/chiqishlar.txt); birinchi qatorida versiyalar: go1.27.4 linux/amd64, Docker Engine
29.8.1, OpenSSH 10.5p1, curl 8.22.0; image ichidagi build `CGO_ENABLED=0` (Dockerfile); VPS'da Debian 13, Docker CE,
`postgres:18-alpine`, `caddy:2`). ssh-keygen chiqaradigan «foydalanuvchi@kompyuter» izohi faylda `…` bilan almashtirilgan.
Skriptda `curl -sS`: chiqish terminal emas, progress chiqmasin; terminalda oddiy `curl` xuddi shu qatorni beradi.
Commit SHA'lari (`5ff81d5`, `1f3b76f`) qayd etilgan sanalar bilan qilingan commit'lardan; sizda boshqa boʻladi.

```console
$ ssh -F lab/ssh_config vps id
uid=1000(deploy) gid=1000(deploy) groups=1000(deploy),996(docker)
$ ssh -F lab/ssh_config root@vps hostname
root@203.0.113.10: Permission denied (publickey).

$ ./deploy.sh
sha256:36faf37a87c0…
Loaded image: bozor:5ff81d5
…
migratsiya 00001_products.sql: 4ms
…
migratsiya 00007_users_role.sql: 2ms
migratsiya versiyasi: 7
…
 Container bozor-api-1 Healthy
deploy: 5ff81d5 ishlayapti

$ curl --resolve bozor.test:443:203.0.113.10 https://bozor.test/health
curl: (60) SSL certificate verification failed: certificate signer not trusted. (CAfile: none CRLfile: none)
$ curl --resolve bozor.test:443:203.0.113.10 --cacert lab/caddy-root.crt https://bozor.test/health
ok 5ff81d5
```

`curl: (60)` matni TLS kutubxonasiga bogʻliq: OpenSSL bilan qurilgan curl `SSL certificate problem: unable to get local
issuer certificate` deydi — maʼnosi bir: sertifikatni imzolagan CA'ga ishonilmaydi. **`-k` (`--insecure`) yechim emas**:
u tekshiruvni butunlay oʻchiradi, oʻrtadagi har qanday server ham «oʻtadi».

Serverda (`deploy@bozor-vps:/opt/bozor`):

```console
$ ls -lA
-rw------- 1 deploy deploy  102 … .env
…
$ docker compose exec db psql -U bozor_app -c 'DROP TABLE orders'
ERROR:  must be owner of table orders
$ ss -tln
State  Recv-Q Send-Q Local Address:Port  Peer Address:Port
LISTEN 0      4096      127.0.0.11:39881      0.0.0.0:*
LISTEN 0      4096         0.0.0.0:80         0.0.0.0:*
LISTEN 0      128          0.0.0.0:22         0.0.0.0:*
LISTEN 0      4096         0.0.0.0:443        0.0.0.0:*
…
```

(`127.0.0.11:…` qatori — VPS-konteynerning oʻzi ulangan Docker tarmogʻining ichki DNS'i, faqat lokal; haqiqiy VPS'da yoʻq.
IPv6 `[::]` qatorlari ham oʻsha uchta port.)

Buzuq versiya (`SMS_TOKEN` talab qiladigan commit; serverdagi `.env`da yoʻq):

```console
$ time ./deploy.sh
Loaded image: bozor:1f3b76f
migratsiya versiyasi: 7
…
container bozor-api-1 is unhealthy
deploy: 1f3b76f sogʻlom emas, rollback
api-1  | xato: SMS_TOKEN qoʻyilmagan
…
 Container bozor-api-1 Healthy
real	0m16.089s
$ curl --resolve bozor.test:443:203.0.113.10 --cacert lab/caddy-root.crt https://bozor.test/health
ok 5ff81d5
```

Bu yerda yangi konteyner ishga tushishi bilan yiqildi (GB-8.01: notoʻgʻri sozlamada server hech narsa ochmaydi).
Kuzatilgani (hujjatda yozilmagan, shu kompyuterda): konteyner toʻxtagach `docker compose up --wait` uni `unhealthy` deb
koʻrdi va ~0,5 soniyada xato bilan qaytdi — 30 soniyalik `--wait-timeout`ni kutmadi. Jarayon tirik, lekin `/health` 200
bermasa (vazifadagi readiness), `--wait` healthcheck natijasini `--wait-timeout`gacha kutadi.

**Uzilish.** Compose api'ni almashtirganda eski konteyner toʻxtaydi (SIGTERM, GB-8.03), yangisi keyin ishga tushadi:
oradagi vaqtda Caddy `502` qaytaradi (`dial tcp: lookup api … no such host`). Videodagi oʻlchovda (har soʻrovdan keyin 0,2 s kutish;
soʻrov vaqti ham qoʻshiladi, `uniq -c lab/kodlar.txt`): `55 200`, `5 502`, `11 200`; boshqa ishga tushirishlarda 1–3 ta `502`, bir marta
`000` (2 soniyada javob kelmadi — `--max-time 2`), jami 1–3 soniya. Uzilishsiz almashtirish uchun bir vaqtda ikki nusxa va ular orasida
almashadigan proxy kerak (blue-green yoki rolling update; Kubernetes'da — GB-12.05).

## Haqiqiy serverda

- **Server**: istalgan provayderdagi Debian/Ubuntu VPS. Yaratishda ochiq kalitingizni (`lab/deploy_key.pub` oʻrniga
  oʻzingizniki, parol bilan: `ssh-keygen -t ed25519`) bering. Birinchi kirishda server kalitining barmoq izini provayder
  konsolidagisi bilan solishtiring. Docker: [docs.docker.com/engine/install/debian](https://docs.docker.com/engine/install/debian/).
- **SSH sozlamasi**: `lab/ssh_config`dagi `Host` blokini `~/.ssh/config`ga koʻchiring (`HostName` — serveringiz IP'si,
  `IdentityFile ~/.ssh/…`), `deploy.sh`dan `-F lab/ssh_config`ni olib tashlang.
- **Firewall**: tashqaridan faqat 22, 80, 443. Diqqat: Docker'ning `ports:` qatori iptables'ga oʻz qoidasini yozadi va
  ufw qoidalarini **chetlab oʻtadi** ([Docker and ufw](https://docs.docker.com/engine/network/packet-filtering-firewalls/#docker-and-ufw)):
  shuning uchun `db` va `api`da `ports` umuman yoʻq. Provayderning tashqi firewall'i bunga bogʻliq emas.
- **docker guruhi = root**: `deploy` foydalanuvchisi Docker'ni boshqaradi, demak amalda root
  ([Docker daemon attack surface](https://docs.docker.com/engine/security/#docker-daemon-attack-surface)). Bu kalitni
  faqat deploy uchun ishlating va parol bilan saqlang.
- **Domen va HTTPS**: domenning DNS **A** yozuvi (IPv6 boʻlsa **AAAA** ham) server IP'siga qarasin; 80 va 443 internetdan
  ochiq boʻlsin. `deploy/Caddyfile`da `bozor.test` oʻrniga domeningiz, `tls internal` qatori **oʻchiriladi**: Caddy
  sertifikatni Let's Encrypt'dan (yoki ZeroSSL'dan) oʻzi oladi va muddati tugashidan oldin yangilaydi
  ([Automatic HTTPS](https://caddyserver.com/docs/automatic-https)). Domen sizniki ekanini Let's Encrypt 80 (HTTP-01) yoki
  443 (TLS-ALPN-01) port orqali tekshiradi ([challenge types](https://letsencrypt.org/docs/challenge-types/)).
  `caddydata` volume'ini oʻchirmang: sertifikat va kalitlar shu yerda (aks holda har safar qayta olinadi va limitga
  urilishingiz mumkin).
- **Image yetkazish**: `docker save | ssh … docker load` — registry'siz, kichik loyiha uchun yetarli. Jamoada odatda CI
  (GB-8.05) image'ni registry'ga (masalan GHCR) commit SHA tegi bilan yuklaydi, server esa `docker compose pull` qiladi.
- **Mavjud bazada** `app-rol.sql` oʻzi ishlamaydi (`/docker-entrypoint-initdb.d/` faqat boʻsh volume'da): bir marta
  qoʻlda — `docker compose exec -T db psql -v ON_ERROR_STOP=1 < app-rol.sql`.
- **Birinchi deploy muvaffaqiyatsiz boʻlsa** rollback qiladigan eski versiya yoʻq (`.env`da `TAG=` boʻsh): rollback
  qadamidagi `docker compose up` `bozor:` degan notoʻgʻri image nomi bilan xato beradi, `yangilash.sh` 1 kodi bilan
  tugaydi. Sababni `docker compose logs api` (yoki oʻsha qadamdagi oxirgi log qatori) aytadi. `${TAG}`da ataylab `:?`
  yoʻq: TAG boʻsh boʻlganda ham `docker compose exec db …` (masalan `app-rol.sql` qoʻlda, GB-8.07'dagi `zaxira.sh`)
  ishlaydi.
- **Eng kam huquq chegarasi**: `bozor_app` sxemani oʻzgartira olmaydi (`DROP`, `CREATE`, `ALTER` — rad), lekin
  qatorlarni oʻzgartira oladi: masalan `UPDATE users SET role = 'admin'` yoki `goose_db_version` qatorlari. Qatorlarni
  parametrli soʻrovlar (GB-5.03) himoya qiladi; kuchliroq chegara — jadval/ustun darajasidagi GRANT (`users.role`ga
  UPDATE yoʻq, `goose_db_version`dan REVOKE). Laboratoriyada jadvallar egasi `bozor` ham superuser (Postgres image'ning
  `POSTGRES_USER`i); haqiqiy serverda egasi ham oddiy rol boʻlsin (`CREATE ROLE bozor_owner LOGIN …`, bazaning egasi),
  superuser esa faqat `postgres`. `CREATE ROLE … PASSWORD` matni `log_statement` yoqilgan serverda log'ga tushishi
  mumkin; `docker inspect` konteyner muhitidagi parollarni koʻrsatadi — serverga kira oladiganlar shularni koʻradi.
- **Migratsiya va ishlayotgan versiya**: migratsiya almashtirishdan **oldin** qoʻllanadi, demak eski versiya yangi
  sxemada ham bir necha soniya ishlaydi, rollback'dan keyin esa doim. Qoida: qoʻshilgan ustun ham eski kodga mos boʻlsin;
  eski kod ishlatmay qoʻygachgina ustunni oʻchiring.
- **Health check almashtirishdan keyin**: `up --wait` eski api'ni toʻxtatib yangisini ishga tushiradi, keyin tekshiradi.
  Buzuq versiya qisqa vaqt sayt oʻrnida turadi (videoda: beshta `502`). Tekshiruvni almashtirishdan oldin qilish uchun
  ikkinchi nusxa kerak (blue-green: `api-yangi` servisi, sogʻlom boʻlsa Caddy upstream'i almashadi; yoki rolling update).
- **SSH**: lab Debian sozlamasida `KbdInteractiveAuthentication no` ham bor (`sshd -T` bilan tekshirildi).
  `PasswordAuthentication no`ning oʻzi barcha usullarni cheklamaydi. `server-tayyor.sh` `sshd -t` bilan sozlamani tekshiradi, keyin `reload`. Haqiqiy serverda root sessiyasini
  yopmasdan, ikkinchi terminalda deploy bilan kirish ishlashini tekshiring. Qoʻshimcha: `AllowUsers deploy`.
  Skript ikkinchi marta ishga tushirilsa, `useradd` «already exists» bilan toʻxtaydi: `.env` parollari qayta yaratilmaydi.
- **deploy.sh** Bash ishlatadi: `set -euo pipefail`, quvurning chapidagi xato ham qaytadi.
  `set -e` oddiy buyruq xatosida chiqadi; `if` shartidagi xato esa `else`ga oʻtadi.
  Skript commit qilinmagan oʻzgarish boʻlsa deploy qilmaydi (`git status --porcelain --untracked-files=all`, yangi fayllar ham): aks holda image tegidagi
  commit ichidagi koddan farq qiladi. `yangilash.sh` tegni faqat SHA belgilaridan iborat boʻlsa qabul qiladi.

## Ikkinchi variant: binary + systemd

`deploy/bozor.service` — Docker'siz yoʻl (Let's Go Further shunday qiladi): `CGO_ENABLED=0 go build -o api ./cmd/api`,
binary `scp` bilan `/opt/bozor/api`ga, sozlama `/etc/bozor/bozor.env` (0600), `useradd --system bozor`,
`sudo systemctl enable --now bozor`. Postgres va Caddy paket sifatida alohida oʻrnatiladi, rollback — eski binary'ni
saqlab, qaytarib qoʻyish. Bu darsda compose tanlandi: CI bilan bir Dockerfile, image lokal quriladi, Postgres va Caddy bitta
faylda, eski image serverda turadi.

## Vazifa

[`TASK.md`](TASK.md): `/health` — readiness. Tekshirish: `go test ./cmd/api -run Ready` (Postgres va Docker kerak emas).
Javob: [`solution/cmd/api/ready.go`](solution/cmd/api/ready.go).

Butun papka testlari (Postgres bilan): `docker compose up -d --wait db`, keyin `go test ./...`. Boshlangʻich kodda faqat
`TestReady…` yiqiladi.

## Manbalar

- Caddy: [Automatic HTTPS](https://caddyserver.com/docs/automatic-https) (shartlar, lokal HTTPS va ildiz sertifikat),
  [reverse_proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy), [tls](https://caddyserver.com/docs/caddyfile/directives/tls),
  [Docker image `caddy`](https://hub.docker.com/_/caddy) (`/data` saqlanishi shart)
- Let's Encrypt: [Challenge types](https://letsencrypt.org/docs/challenge-types/)
- OpenSSH: [ssh-keygen(1)](https://man.openbsd.org/ssh-keygen), [ssh_config(5)](https://man.openbsd.org/ssh_config),
  [sshd_config(5)](https://man.openbsd.org/sshd_config); [RFC 4252 §7](https://www.rfc-editor.org/rfc/rfc4252#section-7) (publickey)
- Docker: [compose up `--wait`](https://docs.docker.com/reference/cli/docker/compose/up/),
  [compose run](https://docs.docker.com/reference/cli/docker/compose/run/),
  [interpolation `${VAR:?}`](https://docs.docker.com/reference/compose-file/interpolation/),
  [restart](https://docs.docker.com/reference/compose-file/services/#restart),
  [Docker and ufw](https://docs.docker.com/engine/network/packet-filtering-firewalls/#docker-and-ufw),
  [security](https://docs.docker.com/engine/security/)
- PostgreSQL 18: [CREATE ROLE](https://www.postgresql.org/docs/18/sql-createrole.html),
  [GRANT](https://www.postgresql.org/docs/18/sql-grant.html),
  [ALTER DEFAULT PRIVILEGES](https://www.postgresql.org/docs/18/sql-alterdefaultprivileges.html),
  [psql `\getenv`](https://www.postgresql.org/docs/18/app-psql.html); [Docker image `postgres`](https://hub.docker.com/_/postgres) (initdb.d)
- goose: [Provider, WithSessionLocker](https://pkg.go.dev/github.com/pressly/goose/v3#WithSessionLocker)
- Go: [cmd/link `-X`](https://pkg.go.dev/cmd/link)
- curl: [manpage](https://curl.se/docs/manpage.html) (`--resolve`, `--cacert`), [SSL certificate verification](https://curl.se/docs/sslcerts.html)
- systemd: [systemd.exec](https://www.freedesktop.org/software/systemd/man/latest/systemd.exec.html),
  [systemd.service](https://www.freedesktop.org/software/systemd/man/latest/systemd.service.html)
- OWASP: [SQL Injection Prevention — Least Privilege](https://cheatsheetseries.owasp.org/cheatsheets/SQL_Injection_Prevention_Cheat_Sheet.html#least-privilege)
- RFC 5737 (hujjat manzillari), RFC 6761 (`.test`), RFC 6797 (HSTS)

Oldingi dars: [`gb-8-05-ci`](../gb-8-05-ci) · keyingi: [`gb-8-07-zaxira-tiklash`](../gb-8-07-zaxira-tiklash) (zaxira
serverda, `/opt/bozor`da: `docker compose exec -T db pg_dump …`). Bogʻliq: [`gb-8-04-docker`](../gb-8-04-docker)
(image, `api health`), [`gb-8-01-config`](../gb-8-01-config) (`.env`, sozlama tekshiruvi), [`gb-8-03-graceful-shutdown`](../gb-8-03-graceful-shutdown)
(SIGTERM), [`gb-5-06-goose-migratsiya`](../gb-5-06-goose-migratsiya) (goose).
