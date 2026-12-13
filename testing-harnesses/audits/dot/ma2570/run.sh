#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2570/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
st="$PWD/ma2570/src-stock"
cand="$PWD/ma2570/src-df88"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
cp "$base/zeros3.go" "$st/"
cp "$base/zeros3.go" "$cand/"
patch --batch --fuzz=0 -d "$cand" -p1 <ma2570/official-df88-s1.patch
test "$(git hash-object "$cand/zeros3.go")" = 9ef84a7b3e0ca25f9eb5aa320801fe421fd05a52
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2570/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
printf 'package main\nimport "time"\nvar remoteCloseGrace time.Duration\n' >"$st/ma2570_stock_compat_test.go"
for arm in stock df88;do
 dir="$PWD/ma2570/src-$arm"
 for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" "$dir/";done
 cp ma2570/shared_test.go "$dir/ma2570_test.go"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$dir"/{zeros3.go,ma2570_test.go});$GOMAXPROCS;$arm"
 export MA2570_ARM="$arm"
 (cd "$dir"; run_phase native "../raw/$arm.log" go test -short -v -run '^TestMA2570SharedReaderWhileClosingOtherHandle$' -count=3 -timeout=155s)
done
printf '0\n' >ma2570/run.exit
