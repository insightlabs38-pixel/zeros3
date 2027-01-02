#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5464/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_PAGE5451_DIR=/tmp/zs-page-directory5445 ZS_PAGE5451_MANIFEST="$r/studies/5445/out/manifest.json"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(git hash-object owner259/zeros3.go)" = d73fae9053e9de0fa35dbe0f09625b228c1411e1
printf '1fa7a834dc1f0efcc67ce6dafde2d5472fd407f0e95d89e05fd421b46f013f49  owner259/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256";sha256sum -c "$out/fixture.sha256"
python studies/5445/produce.py >"$out/produce-replay.txt" 2>&1
sha256sum -c "$out/inputs-preflight.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/contentheaders5464.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner259/zeros3.go studies/5451/reference_test.go studies/5464/relation_test.go "$build/"
patch -s "$build/zeros3.go" studies/5464/patch.diff
test "$(git hash-object "$build/zeros3.go")" = 4b8535dfdf3b2120697e095e96696a7ae993e0cb
printf '52e4f6cbe73000047e29e013a62c54eb3879f6cbade23d58ae9b93f38371e123  %s\n' "$build/zeros3.go"|sha256sum -c -
set +e;(cd "$build";GOGC=90 go test -v -run '^TestNative(CachedPageDirectory5451|ContentRelationHeaderCache5464)$' -timeout=20m zeros3.go reference_test.go relation_test.go) >"$out/candidate.txt" 2>&1
rc=$?;set -e;test "$rc" = 0 || { echo "$rc" >"$out/native-reference.exit";exit "$rc"; }
set +e;(cd "$build";GOGC=80 go test -race -v -run '^TestNative(CachedPageDirectory5451|ContentRelationHeaderCache5464)$' -timeout=20m zeros3.go reference_test.go relation_test.go) >"$out/race.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/race.exit";test "$rc" = 0 || { echo "$rc" >"$out/native-reference.exit";exit "$rc"; }
cp owner259/zeros3.go "$build/zeros3.go";python studies/5464/patch.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = 4b8535dfdf3b2120697e095e96696a7ae993e0cb
printf 'replay exact engine 4b8535dfdf3b2120697e095e96696a7ae993e0cb\n' >"$out/replay.txt"
cat "$out/candidate.txt" "$out/race.txt" >"$out/native-stage.txt"
echo 0 >"$out/native-reference.exit"
