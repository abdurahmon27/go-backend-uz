#!/usr/bin/env bash
# ci-yerel.sh — .github/workflows/ci.yml'dagi qadamlarni GitHub'siz, shu kompyuterda, Docker'da bajaradi (GB-8.05).
#
# Bu GitHub Actions EMAS, uning qadamlarini lokal takrorlash:
#   runner         → buildpack-deps:resolute konteyneri (Ubuntu 26.04, ichida gcc; ubuntu-latest ham 26.04)
#   checkout       → shu papkaning nusxasi konteynerga (docker cp)
#   setup-go       → go.mod'dagi `go` qatori: «1.27» → eng soʻnggi 1.27.x, «1.27.3» → aynan shu versiya;
#                    go.dev/dl'dan yuklanadi, Docker volume'da saqlanadi (keyingi safar yuklanmaydi)
#   kesh           → modullar va build keshi Docker volume'larda (setup-go'ning keshi kabi)
#   services       → Postgres konteyneri; runner uning tarmogʻini ulashadi, shuning uchun localhost:5432 ishlaydi
#   run: qatorlari → ci.yml'dan oʻqiladi va xuddi shu tartibda, `bash -e` bilan bajariladi
# Qadam xato bilan tugasa, shu job'ning qolgan qadamlari oʻtkazib yuboriladi (GitHub'dagidek).
# Natija: har job uchun bitta qator (✅ / ❌ / ⏭️), xato qadamning log'i uning ostida. Job'lar
# bir-biriga bogʻliq emas: test qizil boʻlsa ham docker job ishlaydi. Docker job'ining qadamlari shu kompyuterda
# bajariladi (docker build baribir shu Docker'da).
#
# Cheklov: faqat shu kursdagi ci.yml shakli (bir qatorli `run:`, `uses:` faqat checkout va setup-go).
# Ishlatish: ./ci-yerel.sh          (hamma job)
#            ./ci-yerel.sh test     (faqat test job)
# Tozalash:  docker volume rm bozor-ci-go bozor-ci-gomod bozor-ci-gocache
set -uo pipefail
cd "$(dirname "$0")"
wf=.github/workflows/ci.yml
only=${1:-}
image=buildpack-deps:resolute

# ci.yml → «job<TAB>tur<TAB>nom<TAB>buyruq» qatorlari. tur: uses | run.
steps=$(awk '
	/^jobs:/ { injobs = 1; next }
	injobs && /^  [a-z][a-z0-9_-]*:[[:space:]]*$/ { job = $1; sub(":", "", job); next }
	injobs && /^      - uses: / { u = $3; sub("@.*", "", u); printf "%s\tuses\t%s\t%s\n", job, u, u; next }
	injobs && /^      - name: / { name = $0; sub(/^      - name: /, "", name); next }
	injobs && /^        run: / { cmd = $0; sub(/^        run: /, "", cmd)
		if (cmd ~ /^[|>]/) { printf "ci-yerel.sh: %s / %s — koʻp qatorli run: qoʻllab-quvvatlanmaydi\n", job, name > "/dev/stderr"; exit 2 }
		printf "%s\trun\t%s\t%s\n", job, name, cmd; next }
' "$wf")

# services.postgres va job env: ci.yml'dagi qiymatlar.
yml() { grep -m1 -E "^ +$1:" "$wf" | sed -E "s/^ +$1: *//"; }
pg_image=$(yml image)
pg_user=$(yml POSTGRES_USER)
pg_pass=$(yml POSTGRES_PASSWORD)
pg_db=$(yml POSTGRES_DB)
db_url=$(yml DATABASE_URL)

job_ctr=""
pg_ctr=""
cleanup() {
	[ -n "$job_ctr" ] && docker rm -f "$job_ctr" >/dev/null 2>&1
	[ -n "$pg_ctr" ] && docker rm -f -v "$pg_ctr" >/dev/null 2>&1
}
trap cleanup EXIT

start_test_job() {
	pg_ctr=$(docker run -d -q -e POSTGRES_USER="$pg_user" -e POSTGRES_PASSWORD="$pg_pass" -e POSTGRES_DB="$pg_db" \
		--health-cmd pg_isready --health-interval 2s --health-retries 30 "$pg_image") || return 1
	until [ "$(docker inspect -f '{{.State.Health.Status}}' "$pg_ctr")" = healthy ]; do sleep 1; done
	info="$pg_image sogʻlom"
	job_ctr=$(docker run -d -q --network "container:$pg_ctr" -w /work \
		-v bozor-ci-go:/opt/go -v bozor-ci-gomod:/root/go/pkg/mod -v bozor-ci-gocache:/root/.cache/go-build \
		-e DATABASE_URL="$db_url" -e CI=true -e PATH=/opt/go/current/bin:/root/go/bin:/usr/local/bin:/usr/bin:/bin \
		"$image" sleep infinity) || return 1
}

# setup-go + check-latest: true: go.mod'dagi versiya; «1.27» → eng soʻnggi 1.27.x (go.dev/dl roʻyxatidan).
setup_go() {
	local want v
	want=$(awk '$1 == "go" { print $2; exit }' go.mod)
	v=$want
	if [[ $want =~ ^[0-9]+\.[0-9]+$ ]]; then
		v=$(curl -fsSL 'https://go.dev/dl/?mode=json&include=all' | grep -oE "\"go${want//./\\.}\.[0-9]+\"" |
			tr -d '"go' | sort -t. -k3,3n | tail -1)
	fi
	[ -n "$v" ] || { echo "Go versiyasi aniqlanmadi (go.mod: $want)"; return 1; }
	docker exec "$job_ctr" bash -e -o pipefail -c "
		if [ ! -x /opt/go/$v/go/bin/go ] || [ ! -x /opt/go/$v/go/bin/gofmt ]; then
			mkdir -p /opt/go/$v && curl -fsSL https://go.dev/dl/go$v.linux-amd64.tar.gz | tar -xz -C /opt/go/$v
		fi
		test -x /opt/go/$v/go/bin/go
		test -x /opt/go/$v/go/bin/gofmt
		ln -sfn /opt/go/$v/go /opt/go/current" || return 1
	info="$info · go$v (go.mod: go $want)"
}

# run_job JOB — job qadamlarini tartib bilan bajaradi. Qaytish: 0 — hammasi oʻtdi, 1 — qizil.
# Chiqish: test job'ida avval service va Go versiyasi qatori, keyin job'ning bitta natija qatori
# (✅ oʻtdi, ❌ xato, ⏭️ oʻtkazib yuborildi), uning ostida xato qadamning log'i («  | » bilan).
run_job() {
	local job=$1 failed=0 kind name cmd log="" started=0 info=""
	if [ "$job" = test ]; then
		start_test_job || return 1
	fi
	local sep=""
	while IFS=$'\t' read -r j kind name cmd; do
		[ "$j" = "$job" ] || continue
		if [ "$kind" = uses ]; then
			[ $failed = 1 ] && continue
			case $name in
			actions/checkout)
				[ "$job" = test ] && docker cp . "$job_ctr:/work" >/dev/null ;;
			actions/setup-go)
				setup_go || { echo "$job: ❌ setup-go"; failed=1; } ;;
			*)
				echo "$job: $name — bu skript faqat checkout va setup-go'ni biladi"; failed=1 ;;
			esac
			continue
		fi
		if [ $started = 0 ]; then
			[ -n "$info" ] && echo "$job: $info"
			printf '%s: ' "$job"
			started=1
		fi
		[ $started = 2 ] && sep="  "
		started=2
		if [ $failed = 1 ]; then
			printf '%s⏭️ %s' "$sep" "$name"
			continue
		fi
		local out code
		if [ "$job" = test ]; then
			out=$(docker exec "$job_ctr" bash -e -c "$cmd" 2>&1)
		else
			out=$(bash -e -c "$cmd" 2>&1)
		fi
		code=$?
		if [ $code = 0 ]; then
			printf '%s✅ %s' "$sep" "$name"
		else
			printf '%s❌ %s' "$sep" "$name"
			log=$out
			failed=1
		fi
	done <<<"$steps"
	echo
	[ -n "$log" ] && printf '%s\n' "$log" | sed 's/^/  | /'
	cleanup
	job_ctr="" pg_ctr=""
	return $failed
}

status=0
for job in $(cut -f1 <<<"$steps" | uniq); do
	[ -n "$only" ] && [ "$only" != "$job" ] && continue
	run_job "$job" || status=1
done
exit $status
