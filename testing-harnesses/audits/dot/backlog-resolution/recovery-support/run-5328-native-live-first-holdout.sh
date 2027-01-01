#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5328/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5157="$r"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(git hash-object owner255/zeros3.go)" = 462a6a2a1081b2d4a6efb59c471ce350b54cba07
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
export ZS_GO_ROOT=/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go
sha256sum -c "$out/inputs-preflight.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/liveusage5328.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner255/zeros3.go studies/5328/reference_test.go owner_helpers1467_test.go "$build/"
set +e
(cd "$build";GOGC=90 go test -v -run '^TestLiveFirstPackUsage5328$' -timeout=15m zeros3.go reference_test.go owner_helpers1467_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-reference.exit";exit "$rc"
