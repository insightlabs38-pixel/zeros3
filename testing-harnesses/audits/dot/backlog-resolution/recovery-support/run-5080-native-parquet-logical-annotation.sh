#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5080="$r" ZS_LOGICAL5080="$r/studies/5080/out/oracle.jsonl"
mkdir -p "$GOCACHE" "$TMPDIR"
out=studies/5080/out
test -f studies/5073/out/qualification.exit && test "$(cat studies/5073/out/qualification.exit)" = 0 || exit 75
test "$(cat studies/5073/out/final-engine.txt)" = "$(cat "$out/parent-prefix.txt")"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
mkdir -p replay5073
if ! test -f replay5073/zeros3.go;then cp owner243/zeros3.go replay5073/zeros3.go;(cd replay5073;patch --fuzz=0 -p1 < ../studies/5073/out/candidate.patch);fi
test "$(git hash-object replay5073/zeros3.go)" = "$(cat "$out/parent-prefix.txt")"
test "$(git hash-object studies/5080/native.patch)" = "$(cat "$out/patch-blob.txt")"
sha256sum -c "$out/inputs-preflight.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh replay5073/zeros3.go "$(cat "$out/parent-prefix.txt")" studies/5080 '^TestParquetLogicalPathAnnotations5080$' producer_guard239_selected_test.go owner_helpers1467_test.go "$out"
