#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5461/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_PYPI5461="$r/fixtures/pypi4979/events.jsonl.gz"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(git hash-object owner259/zeros3.go)" = d73fae9053e9de0fa35dbe0f09625b228c1411e1
printf '1fa7a834dc1f0efcc67ce6dafde2d5472fd407f0e95d89e05fd421b46f013f49  owner259/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256";sha256sum -c "$out/fixture.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/capturequery5461.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner259/zeros3.go studies/5461/reference_test.go "$build/";cp studies/5418/reference_test.go "$build/producer5418_test.go"
patch -s "$build/zeros3.go" studies/5461/patch.diff
test "$(git hash-object "$build/zeros3.go")" = 4dc2788ab3ef40721fb11fe06f21a3498a4455ea
printf '602e798c16e8c6a6d307f7df45f27bce9eb2aa0d02e312115f567f03e402df1d  %s\n' "$build/zeros3.go"|sha256sum -c -
set +e
(cd "$build";GOGC=90 ZS_CANDIDATE5461=1 go test -v -run '^TestNativeSQLCaptureSeries5461$' -timeout=20m zeros3.go reference_test.go producer5418_test.go) >"$out/candidate.txt" 2>&1
b=$?
set -e
test "$b" = 0 || { echo "$b" >"$out/native-reference.exit";exit "$b"; }
set +e
(cd "$build";GOGC=80 ZS_CANDIDATE5461=1 go test -race -v -run '^TestNativeSQLCaptureSeries5461$' -timeout=20m zeros3.go reference_test.go producer5418_test.go) >"$out/race.txt" 2>&1
c=$?
set -e
echo "$c" >"$out/race.exit";test "$c" = 0 || { echo "$c" >"$out/native-reference.exit";exit "$c"; }
cp owner259/zeros3.go "$build/zeros3.go";python studies/5461/patch.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = 4dc2788ab3ef40721fb11fe06f21a3498a4455ea
printf 'replay exact engine 4dc2788ab3ef40721fb11fe06f21a3498a4455ea\n' >"$out/replay.txt"
cat "$out/candidate.txt" "$out/race.txt" >"$out/native-stage.txt"
echo 0 >"$out/native-reference.exit"
