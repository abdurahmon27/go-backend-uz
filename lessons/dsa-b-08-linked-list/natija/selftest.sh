#!/usr/bin/env bash
# Papka self-testi (DSA-WRITER §6) + vazifa checker'ini rad etilishi kerak boʻlgan variantlar bilan sinash.
# bash natija/selftest.sh > natija/selftest.txt
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
w=$(mktemp -d "${TMPDIR:-/tmp}/dsa-b-08-self-XXXXXX")
trap 'rm -rf "$w"' EXIT
echo "# folder self-test $(date -Iseconds)"
echo '$ gofmt -l . && go vet ./...'
gofmt -l .
go vet ./... && echo "(no output)"
echo '$ go test . ; echo "starter exit $?"'
go test . 2>&1
echo "starter exit $?"
echo '$ (cd solution && go test ./...)'
(cd solution && go test ./... 2>&1)
echo '$ cp -r . $t && cp solution/*.go $t/ && (cd $t && go test ./...)'
t=$w/copy
mkdir -p "$t"
cp -r . "$t"
cp solution/*.go "$t"/
(cd "$t" && go test ./... 2>&1)
echo '$ go test -run '"'"'^$'"'"' -bench . -benchtime 1x ./...   # smoke: hamma sub-benchmark (Walk 2^10…2^23 ham)'
go test -run '^$' -bench . -benchtime 1x ./... > "$w/smoke.txt" 2>&1
echo "benchmark lines: $(grep -cE '^Benchmark' "$w/smoke.txt")"
grep -E '^(ok|FAIL)|panic' "$w/smoke.txt"
for m in natija/mutant/*.go.txt; do
	name=$(basename "$m" .go.txt)
	t=$w/$name
	mkdir -p "$t"
	cp -r . "$t"
	cp solution/*.go "$t"/
	cp "$m" "$t/palindrome.go"
	echo "## mutant $name: $(sed -n 3p "$m")"
	(cd "$t" && go test . 2>&1 | grep -E 'TASK.md|^ok|^FAIL|panic: runtime' | head -2)
done
