#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_PIN5102="$r/studies/5061/out/source.json" ZS_GO_ROOT="$base/zs-dot.xdz0Ui/toolchain/go"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5102/out
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(git hash-object owner247/zeros3.go)" = 022cfe98d3b9732637255e36028201648bcdcb7b
sha256sum -c "$out/inputs.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
w=$(mktemp -d "$TMPDIR/records5102.XXXXXX");trap 'rm -rf -- "$w"' EXIT
cp owner247/zeros3.go "$w/";cp owner_helpers1467_test.go "$w/";cp studies/5102/reference_test.go "$w/"
go version >"$out/go-version.txt"
set +e
(cd "$w";go test -v -timeout 30m -run '^TestRecordChangesHistoricalClosure5102$' *.go) >"$out/native-reference.txt" 2>"$out/native-reference-error.txt"
rc=$?;echo "$rc" >"$out/native-reference.exit";exit "$rc"
