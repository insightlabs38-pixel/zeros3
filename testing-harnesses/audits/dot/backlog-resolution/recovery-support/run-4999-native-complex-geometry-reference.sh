#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_COMPLEX4998="$r/fixtures/complex4998" ZS_COMPLEX4998_ORACLE="$r/studies/4998/out/reference.jsonl"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/4999/out
if test -f "$out/native-reference.exit";then exit "$(cat "$out/native-reference.exit")";fi
test "$(git hash-object replay4933/zeros3.go)" = f3200c5f9813542b52085d86d05bcacd4bc1c9a2
test "$(cat studies/4998/out/reference.exit)" = 0
sha256sum -c "$out/inputs.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
w=$(mktemp -d "$TMPDIR/complex4999.XXXXXX");trap 'rm -rf -- "$w"' EXIT
cp replay4933/zeros3.go studies/4999/reference_test.go "$w/"
go version > "$out/go-version.txt"
set +e
(cd "$w";go test -v -run '^TestComplexArchiveGeometry4999$' zeros3.go reference_test.go) > "$out/native-reference.txt" 2>"$out/native-reference-error.txt"
rc=$?;echo "$rc" > "$out/native-reference.exit";exit "$rc"
