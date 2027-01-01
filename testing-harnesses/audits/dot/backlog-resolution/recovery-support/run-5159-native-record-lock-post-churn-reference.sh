#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5159="$r"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5159/out
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(cat studies/5143/out/qualification.exit)" = 0
if ! test -f replay5143/zeros3.go;then mkdir -p replay5143;cp owner247/zeros3.go replay5143/zeros3.go;(cd replay5143;patch --fuzz=0 -p1 < ../studies/5143/out/candidate.patch);fi
test "$(git hash-object replay5143/zeros3.go)" = 55c73b27c3b85cad293d88187c5c6fad27bfe5e0
sha256sum -c "$out/inputs.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
w=$(mktemp -d "$TMPDIR/lock5159.XXXXXX");trap 'rm -rf -- "$w"' EXIT
cp replay5143/zeros3.go "$w/";cp owner_helpers1467_test.go "$w/";cp studies/5159/{incumbent_test.go,reference_test.go} "$w/"
go version >"$out/go-version.txt"
if ! test -f "$out/normal.exit";then set +e;(cd "$w";go test -v -timeout 30m -run '^TestRecordLockActualPostChurn5159$' *.go) >"$out/normal.txt" 2>"$out/normal-error.txt";rc=$?;echo "$rc" >"$out/normal.exit";test "$rc" = 0;fi
test "$(cat "$out/normal.exit")" = 0
if ! test -f "$out/race.exit";then
 set +e
 (cd "$w";go test -race -c -o "$w/test" *.go) >"$out/race-build.txt" 2>&1
 rc=$?;echo "$rc" >"$out/race-build.exit";set -e;test "$rc" = 0
 set +e
 (cd "$w";env GOGC=90 "$w/test" -test.v -test.timeout=30m -test.run '^TestRecordLockActualPostChurn5159$') >"$out/race.txt" 2>"$out/race-error.txt"
 rc=$?;echo "$rc" >"$out/race.exit";set -e;test "$rc" = 0
fi
test "$(cat "$out/race-build.exit")" = 0
test "$(cat "$out/race.exit")" = 0
cat "$out/normal.txt" "$out/race.txt" >"$out/native-reference.txt"
: >"$out/native-reference-error.txt"
echo 0 >"$out/native-reference.exit"
