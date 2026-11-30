#!/usr/bin/env bash
# GB-8.04 videosidagi har buyruqni shu kompyuterda qayta ishga tushiradi; chiqishlar chiqishlar.txt'da.
# Ishga tushirish (papka ildizidan): bash _video/chiqishlar.sh > _video/chiqishlar.txt 2>&1
# Kerak: Docker (BuildKit), golang:1.27 va gcr.io/distroless/static-debian13:nonroot image'lari (birinchi build ularni
# yuklaydi), postgres:18-alpine, goose (go install github.com/pressly/goose/v3/cmd/goose@v3.30.2), curl,
# boʻsh 5584 va 8784 portlar. Oxirida yaratilgan image'lar, konteynerlar va volume oʻchiriladi (asos image'lar qoladi).
#
# Skript papkaning nusxasida ishlaydi (videodagi kabi: oʻz git repongiz, cp .env.example .env qilingan).
# Build chiqishi --progress=plain: har qadam alohida qatorda (terminalda Docker xuddi shu qadamlarni jonli koʻrsatadi).
#
# Bosqichlar (videodagi tartib):
#   1. oddiy     — bitta bosqichli Dockerfile.oddiy: hajm, docker history, .env image ichida
#   2. ignore    — .dockerignore: .env endi image'da yoʻq
#   3. kesh-1    — Dockerfile.oddiy'da bitta qator oʻzgarsa: modullar qayta yuklanadi
#   4. multi     — Dockerfile (multi-stage, distroless): hajm; bitta qator oʻzgarsa: go mod download keshdan
#   5. scratch   — ikkinchi bosqich scratch'da: «USER nonroot» xatosi va raqamli USER bilan tuzatilgani
#   6. cgo       — CGO_ENABLED=0'siz: exec /api: no such file or directory
#   7. compose   — API + Postgres: up --build --wait, curl, top (UID), stop sekin soʻrov paytida
#   8. vazifa    — go test: starter yiqiladi, solution oʻtadi; solution compose'da api Healthy
#   9. chuqurroq — RUN --mount=type=cache: build keshi build'lar orasida saqlanadi
set -u
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 PATH=$HOME/go/bin:$PATH
src=$(cd "$(dirname "$0")/.." && pwd)
w=$(mktemp -d)
t=$w/bozor
mkdir -p "$t" && cp -r "$src"/. "$t"/ && rm -rf "$t"/_video "$t"/solution "$t"/.dockerignore "$t"/api "$t"/.env "$t"/README.md "$t"/TASK.md
cd "$t"
git init -q && git add -A && git -c user.name=lab -c user.email=lab@bozor.test commit -qm bozor
sed 's/PAROL/bozor-lab/' .env.example > .env # GB-8.01: cp .env.example .env, keyin haqiqiy parol
unset PORT HOST DATABASE_URL POSTGRES_PASSWORD

show() { echo "\$ $1"; bash -c "$1" 2>&1; echo "(kod: $?)"; }
cleanup() {
	docker compose down -v --rmi local >/dev/null 2>&1
	docker rmi -f bozor:oddiy bozor:distroless bozor:scratch bozor:cgo bozor:cgo-build bozor:kesh bozor:shell >/dev/null 2>&1
}
cleanup
for p in 5584 8784; do if ss -ltn | grep -q ":$p "; then echo "$p band"; exit 1; fi; done

echo "== versiyalar"
go version
docker version --format 'Docker Engine {{.Server.Version}}'
docker compose version
for i in golang:1.27 gcr.io/distroless/static-debian13:nonroot postgres:18-alpine; do docker image ls --format '{{.Repository}}:{{.Tag}} {{.ID}} {{.Size}}' "$i"; done
docker run --rm golang:1.27 sh -c 'gcc --version | head -1; . /etc/os-release; echo "$PRETTY_NAME"'

echo; echo "== 1. oddiy"
cat Dockerfile.oddiy
show "docker build --progress=plain -t bozor:oddiy -f Dockerfile.oddiy ."
show "docker images bozor"
show "docker history bozor:oddiy"
show "docker run --rm bozor:oddiy du -sh /root/.cache/go-build /go/pkg/mod /api"
show "docker run --rm bozor:oddiy go env CGO_ENABLED"
show "docker run --rm bozor:oddiy cat /src/.env"

echo; echo "== 2. .dockerignore"
cp "$src"/.dockerignore .
show "cat .dockerignore"
show "docker build -q -t bozor:oddiy -f Dockerfile.oddiy . && docker run --rm bozor:oddiy cat /src/.env"
show "docker run --rm bozor:oddiy ls -a /src"

echo; echo "== 3. kesh-1: Dockerfile.oddiy, bitta qator oʻzgardi"
show "echo '// kesh sinovi' >> cmd/api/handlers.go"
show "docker build --progress=plain -t bozor:oddiy -f Dockerfile.oddiy ."

echo; echo "== 4. multi-stage"
cat Dockerfile
show "docker build -q -t bozor:distroless . && docker images bozor"
show "echo '// kesh sinovi' >> cmd/api/handlers.go && docker build --progress=plain -t bozor:distroless ."
show "docker history bozor:distroless"
show "docker inspect -f '{{.Config.User}} {{.Config.Entrypoint}}' bozor:distroless"
# -s -w va -trimpath: xostda, bir xil kod (CGO_ENABLED=0)
go build -o "$w/a-oddiy" ./cmd/api && go build -trimpath -ldflags="-s -w" -o "$w/a-kichik" ./cmd/api
echo "binary: oddiy $(stat -c %s "$w/a-oddiy") bayt, -trimpath -s -w $(stat -c %s "$w/a-kichik") bayt"
echo "ichida uy papkasi yoʻli: oddiy $(strings "$w/a-oddiy" | grep -c "$HOME") marta, -trimpath $(strings "$w/a-kichik" | grep -c "$HOME") marta"

echo; echo "== 5. scratch"
show "docker build -q -t bozor:scratch -f boshqa/Dockerfile.scratch-xato . && docker run --rm bozor:scratch"
show "grep -E '^(FROM|USER)' boshqa/Dockerfile.scratch"
show "docker build -q -t bozor:scratch -f boshqa/Dockerfile.scratch . && docker run --rm bozor:scratch"
show "docker images bozor"

echo; echo "== 5b. shell shakli: ENTRYPOINT /api (kvadrat qavssiz)"
show "docker build -q -t bozor:shell -f boshqa/Dockerfile.shell . && docker run --rm bozor:shell"
show "docker inspect -f '{{.Config.Entrypoint}}' bozor:shell"

echo; echo "== 6. cgo"
show "docker build -q -t bozor:cgo -f boshqa/Dockerfile.cgo . && docker run --rm bozor:cgo"
show "docker build -q --target build -t bozor:cgo-build -f boshqa/Dockerfile.cgo . && docker run --rm bozor:cgo-build ldd /api"
show "docker run --rm bozor:cgo-build go env CGO_ENABLED"

echo; echo "== 7. compose"
# sekin — /health'ga namoyish uchun vaqtincha kutish (GB-8.03'ning «sekin-kod» sahnasi; papkada bu qatorlar yoʻq).
python3 - <<'PY'
p='cmd/api/handlers.go'; s=open(p).read()
old='''func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ok")'''
new='''func healthHandler(w http.ResponseWriter, r *http.Request) {
	d, _ := time.ParseDuration(r.FormValue("sekin")) // namoyish uchun, vaqtincha
	time.Sleep(d)
	fmt.Fprintln(w, "ok")'''
assert old in s; open(p,'w').write(s.replace(old,new))
PY
show "docker compose up -d --build --wait"
show "curl -s localhost:8784/health"
show "docker compose top api"
show "docker compose logs api"
# README uchun: migratsiya va seed (videoda yoʻq), keyin haqiqiy maʼlumot
GOOSE_DRIVER=postgres GOOSE_DBSTRING=postgres://bozor:bozor-lab@localhost:5584/bozor GOOSE_MIGRATION_DIR=migrations goose up 2>&1 | tail -1
docker compose exec -T db psql -q -f /lab/seed.sql 2>&1
show "curl -s localhost:8784/products"

echo; echo "== 7b. stop: sekin soʻrov paytida"
show "curl -sS 'localhost:8784/health?sekin=3s'" &
sleep 1
show "time docker compose stop api"
wait
show "docker compose logs api | tail -n 3"
show "docker compose ps -a api --format '{{.Name}} {{.Status}}'"

echo; echo "== 8. vazifa"
show "go test ./cmd/api -run Health"
cp "$src"/solution/cmd/api/health.go cmd/api/health.go
cp "$src"/solution/compose.yaml compose.yaml
show "go test ./cmd/api -run Health"
show "docker compose up -d --build --wait"
show "docker compose ps api --format '{{.Name}} {{.Status}}'"
show "docker inspect -f '{{json .State.Health.Log}}' gb804-api-1 | head -c 300; echo"

echo; echo "== 9. chuqurroq: build keshi (RUN --mount=type=cache)"
sed 's#^RUN CGO_ENABLED=0 go build#RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build#' Dockerfile > "$w/Dockerfile.kesh"
grep -n "mount" "$w/Dockerfile.kesh"
docker build -q -t bozor:kesh -f "$w/Dockerfile.kesh" . >/dev/null
echo '// kesh sinovi 2' >> cmd/api/handlers.go
show "docker build --progress=plain -t bozor:kesh -f $w/Dockerfile.kesh . 2>&1 | grep -E 'go build|DONE [0-9.]+s$' | tail -n 4"

echo; echo "== tozalash"
cleanup
docker images bozor --format '{{.Repository}}:{{.Tag}}'; docker volume ls -q | grep gb804 || echo "volume yoʻq"
rm -rf "$w"
