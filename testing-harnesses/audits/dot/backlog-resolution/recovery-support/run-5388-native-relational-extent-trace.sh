#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5388/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_PYPI5388="$r/fixtures/pypi4979/events.jsonl.gz"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(git hash-object owner259/zeros3.go)" = d73fae9053e9de0fa35dbe0f09625b228c1411e1
printf '1fa7a834dc1f0efcc67ce6dafde2d5472fd407f0e95d89e05fd421b46f013f49  owner259/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
printf 'f04870220dda2b97d2489ac914d9614429a93c25c724f8ecc7adb340a71f50c4  fixtures/pypi4979/events.jsonl.gz\n'|sha256sum -c -
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/relextent5388.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner259/zeros3.go studies/5388/reference_test.go "$build/"
python studies/5388/instrument.py "$build/zeros3.go";gofmt -w "$build/zeros3.go";git hash-object "$build/zeros3.go" > "$out/instrumented-engine.txt";sha256sum "$build/zeros3.go"|cut -d' ' -f1 >> "$out/instrumented-engine.txt"
set +e;(cd "$build";GOGC=90 go test -v -run '^TestActualRelationalExtentTrace5388$' -timeout=20m zeros3.go reference_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-reference.exit";exit "$rc"
