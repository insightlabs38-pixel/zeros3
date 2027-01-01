#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5113="$r" ZS_OUT5113=/tmp/zs-nested5113-projected
mkdir -p "$GOCACHE" "$TMPDIR" "$ZS_OUT5113"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5113/out
test ! -f "$out/native-reference.exit" || test "$(cat "$out/native-reference.exit")" = 0
test "$(git hash-object owner247/zeros3.go)" = 022cfe98d3b9732637255e36028201648bcdcb7b
sha256sum -c "$out/inputs.sha256"
if ! test -f /tmp/zs-nested5106/repeated_no_annotation.parquet;then python studies/5106/fetch.py > /tmp/zs-nested5113-source.jsonl;cmp /tmp/zs-nested5113-source.jsonl studies/5106/out/source.jsonl;fi
if ! test -f "$out/native-reference.exit";then
 if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
 w=$(mktemp -d "$TMPDIR/legacy5113.XXXXXX");trap 'rm -rf -- "$w"' EXIT
 cp owner247/zeros3.go "$w/";cp owner_helpers1467_test.go "$w/";cp studies/5113/reference_test.go "$w/"
 go version >"$out/go-version.txt"
 set +e;(cd "$w";go test -v -timeout 30m -run '^TestLegacyNestedProjectionReference5113$' *.go) >"$out/native-reference.txt" 2>"$out/native-reference-error.txt";rc=$?;echo "$rc" >"$out/native-reference.exit";set -e;test "$rc" = 0
fi
if ! test -f "$out/external.exit";then set +e;python studies/5113/verify.py "$ZS_OUT5113" >"$out/external.jsonl" 2>"$out/external-error.txt";rc=$?;echo "$rc" >"$out/external.exit";exit "$rc";fi
exit "$(cat "$out/external.exit")"
