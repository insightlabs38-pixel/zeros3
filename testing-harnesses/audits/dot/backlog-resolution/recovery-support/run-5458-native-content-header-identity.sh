#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5458/out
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
build=$(mktemp -d "$TMPDIR/headeridentity5458.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner259/zeros3.go studies/5458/reference_test.go "$build/";cp studies/5451/reference_test.go "$build/producer5451_test.go"
patch -s "$build/zeros3.go" studies/5451/patch.diff
test "$(git hash-object "$build/zeros3.go")" = 4c95db1f9fc8d778e16bcf089e3f1c71ddb1ae58
printf 'fccc5a8e72a3995e6bedd4730b0dad3bf9947e070eef72ce423d9ec6c679f470  %s\n' "$build/zeros3.go"|sha256sum -c -
set +e;(cd "$build";GOGC=90 go test -v -run '^TestNativeContentHeaderIdentity5458$' -timeout=20m zeros3.go reference_test.go producer5451_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-reference.exit";exit "$rc"
