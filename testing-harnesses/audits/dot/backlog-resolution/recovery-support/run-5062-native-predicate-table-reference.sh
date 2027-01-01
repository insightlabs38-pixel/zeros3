#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_SELECT5039=/tmp/zs-select5039 ZS_PRED5043=/tmp/zs-pred5043 ZS_PRED5043_ORACLE="$r/studies/5043/out/reference.jsonl" ZS_TABLE5062=/tmp/zs-table5062
mkdir -p "$GOCACHE" "$TMPDIR" "$ZS_TABLE5062"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5062/out
if test -f "$out/native-reference.exit" && test "$(cat "$out/native-reference.exit")" != 0;then exit "$(cat "$out/native-reference.exit")";fi
test "$(git hash-object owner243/zeros3.go)" = 6f5741f0d18cad7c1c7cc4a8ace186d51525c23b
sha256sum -c "$out/inputs.sha256"
if ! test -f "$out/native-reference.exit";then
 if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
 w=$(mktemp -d "$TMPDIR/table5062.XXXXXX");trap 'rm -rf -- "$w"' EXIT
 cp owner243/zeros3.go "$w/";cp studies/5062/reference_test.go "$w/"
 test "$(git hash-object owner_helpers1467_test.go)" = 3c77200d70e4c1022b2c56daecfdfaa9d0106235
 cp owner_helpers1467_test.go "$w/"
 go version > "$out/go-version.txt"
 set +e
 (cd "$w";go test -v -timeout 30m -run '^TestNativePredicateDeleteCommit5062$' zeros3.go owner_helpers1467_test.go reference_test.go) > "$out/native-reference.txt" 2> "$out/native-reference-error.txt"
 rc=$?;echo "$rc" > "$out/native-reference.exit";set -e;test "$rc" = 0
fi
if ! test -f "$out/external.exit";then
 set +e
 python studies/5062/verify.py "$ZS_SELECT5039" "$ZS_TABLE5062" "$ZS_PRED5043" > "$out/external.jsonl" 2> "$out/external-error.txt"
 rc=$?;echo "$rc" > "$out/external.exit";exit "$rc"
fi
exit "$(cat "$out/external.exit")"
