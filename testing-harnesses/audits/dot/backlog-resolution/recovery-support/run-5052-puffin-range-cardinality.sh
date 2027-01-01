#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_PUFFIN5052_ORACLE="$r/studies/5052/out/reference.jsonl" ZS_PUFFIN5045="$r/fixtures/puffin5045"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5052/out
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
test "$(cat studies/5047/out/qualification.exit)" = 0
test "$(git hash-object replay5047/zeros3.go)" = c8f167cb40fe561d8f55d7b07f2de8852b0e4b25
test "$(git hash-object studies/5052/native.patch)" = "$(cat "$out/patch-blob.txt")"
sha256sum -c "$out/inputs-preflight.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh replay5047/zeros3.go c8f167cb40fe561d8f55d7b07f2de8852b0e4b25 studies/5052 '^TestPuffinCountRange5052$' producer_guard239_selected_test.go owner_helpers1467_test.go "$out"
