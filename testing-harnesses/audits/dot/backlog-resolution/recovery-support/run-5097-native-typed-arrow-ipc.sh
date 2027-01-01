#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5097="$r" ZS_OUT5097=/tmp/zs-arrow5097-native
mkdir -p "$GOCACHE" "$TMPDIR" "$ZS_OUT5097"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5097/out
test ! -f "$out/qualification.exit" || test "$(cat "$out/qualification.exit")" = 0
test "$(cat studies/5090/out/qualification.exit)" = 0
test "$(cat studies/5090/out/external.exit)" = 0
if ! test -f replay5090/zeros3.go;then
 mkdir -p replay5090
 cp owner247/zeros3.go replay5090/zeros3.go
 (cd replay5090;patch -p1 < ../studies/5090/out/candidate.patch)
fi
test "$(git hash-object replay5090/zeros3.go)" = "$(cat "$out/parent-prefix.txt")"
test "$(git hash-object studies/5097/native.patch)" = "$(cat "$out/patch-blob.txt")"
sha256sum -c "$out/inputs-preflight.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
if ! test -f "$out/qualification.exit";then
 bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh replay5090/zeros3.go 686a6f66e58e9152f0fbadbeb62cbaf765be393d studies/5097 '^TestTypedArrow.*5097$' producer_guard239_selected_test.go owner_helpers1467_test.go "$out"
fi
if ! test -f "$out/external.exit";then
 set +e;python studies/5097/verify_native.py "$ZS_OUT5097" "$ZS_OUT5097" >"$out/external.jsonl" 2>"$out/external-error.txt";rc=$?;echo "$rc" >"$out/external.exit";exit "$rc"
fi
exit "$(cat "$out/external.exit")"
