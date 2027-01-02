#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5432/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_PYPI5432="$r/fixtures/pypi4979/events.jsonl.gz"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(git hash-object owner259/zeros3.go)" = d73fae9053e9de0fa35dbe0f09625b228c1411e1
printf '1fa7a834dc1f0efcc67ce6dafde2d5472fd407f0e95d89e05fd421b46f013f49  owner259/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256";sha256sum -c "$out/fixture.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/sqlfactplan5432.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner259/zeros3.go studies/5432/reference_test.go "$build/"
set +e
(cd "$build";GOGC=90 go test -v -run '^TestNativeClosedFactGroup5432$' -timeout=20m zeros3.go reference_test.go) >"$out/baseline.txt" 2>&1
a=$?
set -e
test "$a" = 0 || { echo "$a" >"$out/native-reference.exit";exit "$a"; }
patch -s "$build/zeros3.go" studies/5432/patch.diff
test "$(git hash-object "$build/zeros3.go")" = d80f890c4f7fc5e5e48da443113e29fbc4be6dc
printf 'd9a2011dfd1b2eed8741d80233fa53bc968ff755dde6bb337ead64db1d15f069  %s\n' "$build/zeros3.go"|sha256sum -c -
set +e
(cd "$build";GOGC=90 ZS_CANDIDATE5432=1 go test -v -run '^TestNativeClosedFactGroup5432$' -timeout=20m zeros3.go reference_test.go) >"$out/candidate.txt" 2>&1
b=$?
set -e
test "$b" = 0 || { echo "$b" >"$out/native-reference.exit";exit "$b"; }
grep -o 'case.*rows[0-9]* digest[a-f0-9]*' "$out/baseline.txt" >"$out/baseline.identity"
grep -o 'case.*rows[0-9]* digest[a-f0-9]*' "$out/candidate.txt" >"$out/candidate.identity"
cmp "$out/baseline.identity" "$out/candidate.identity"
set +e
(cd "$build";GOGC=80 ZS_CANDIDATE5432=1 go test -race -v -run '^TestNativeClosedFactGroup5432$' -timeout=20m zeros3.go reference_test.go) >"$out/race.txt" 2>&1
c=$?
set -e
echo "$c" >"$out/race.exit";test "$c" = 0 || { echo "$c" >"$out/native-reference.exit";exit "$c"; }
cp owner259/zeros3.go "$build/zeros3.go";python studies/5432/patch.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = d80f890c4f7fc5e5e48da443113e29fbc4be6dc
printf 'replay exact engine d80f890c4f7fc5e5e48da443113e29fbc4be6dc\n' >"$out/replay.txt"
cat "$out/baseline.txt" "$out/candidate.txt" "$out/race.txt" >"$out/native-stage.txt"
echo 0 >"$out/native-reference.exit"
