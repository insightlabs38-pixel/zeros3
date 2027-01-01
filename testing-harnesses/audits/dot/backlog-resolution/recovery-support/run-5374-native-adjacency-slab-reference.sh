#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5374/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5374="$r"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(git hash-object owner255/zeros3.go)" = 462a6a2a1081b2d4a6efb59c471ce350b54cba07
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
test "$(cat studies/5371/out/native-reference.exit)" = 0
sha256sum -c studies/5371/out/ordinal-pages.sha256
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/graphslab5374.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner255/zeros3.go studies/5374/{reference_test.go,variant_test.go} "$build/"
set +e
(cd "$build";GOGC=90 go test -v -run '^TestNativeAdjacencySlab5374$' -timeout=15m zeros3.go reference_test.go variant_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-reference.exit";exit "$rc"
