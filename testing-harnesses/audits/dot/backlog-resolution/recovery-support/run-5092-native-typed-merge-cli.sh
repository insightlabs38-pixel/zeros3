#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5092="$r"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5092/out
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
test "$(cat studies/5086/out/qualification.exit)" = 0
test "$(cat studies/5086/out/final-engine.txt)" = cf2f3af479ce3ea9cf05ad4fffff4e9122554c48
if ! test -f replay5086/zeros3.go;then
 mkdir -p replay5086
 cp owner247/zeros3.go replay5086/zeros3.go
 (cd replay5086; patch -p1 < ../studies/5086/out/candidate.patch)
fi
test "$(git hash-object replay5086/zeros3.go)" = "$(cat "$out/parent-prefix.txt")"
test "$(git hash-object studies/5092/native.patch)" = "$(cat "$out/patch-blob.txt")"
sha256sum -c "$out/inputs-preflight.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh replay5086/zeros3.go cf2f3af479ce3ea9cf05ad4fffff4e9122554c48 studies/5092 '^TestRecordMergeCLI.*5092$' producer_guard239_selected_test.go owner_helpers1467_test.go "$out"
