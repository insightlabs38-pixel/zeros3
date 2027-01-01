#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5090="$r" ZS_OUT5090=/tmp/zs-typed5090
mkdir -p "$GOCACHE" "$TMPDIR" "$ZS_OUT5090"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5090/out
test ! -f "$out/qualification.exit" || test "$(cat "$out/qualification.exit")" = 0
test "$(git hash-object owner247/zeros3.go)" = 022cfe98d3b9732637255e36028201648bcdcb7b
test "$(git hash-object studies/5090/native.patch)" = "$(cat "$out/patch-blob.txt")"
sha256sum -c "$out/inputs-preflight.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
if ! test -f "$out/qualification.exit";then
 bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh owner247/zeros3.go 022cfe98d3b9732637255e36028201648bcdcb7b studies/5090 '^TestTypedScanColumn.*5090$' producer_guard239_selected_test.go owner_helpers1467_test.go "$out"
fi
if ! test -f "$out/external.exit";then
 set +e;python studies/5090/verify.py "$ZS_OUT5090" >"$out/external.jsonl" 2>"$out/external-error.txt";rc=$?;echo "$rc" >"$out/external.exit";exit "$rc"
fi
exit "$(cat "$out/external.exit")"
