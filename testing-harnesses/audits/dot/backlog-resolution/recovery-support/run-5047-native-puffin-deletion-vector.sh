#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_PUFFIN5045="$r/fixtures/puffin5045" ZS_PUFFIN5045_ORACLE="$r/studies/5045/out/reference.jsonl"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5047/out
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
test "$(git hash-object owner243/zeros3.go)" = 6f5741f0d18cad7c1c7cc4a8ace186d51525c23b
test "$(git hash-object producer_guard243_test.go)" = 9a02db6a1c7d7f0f9a0a6da2ddec31ad8921948e
test "$(git hash-object producer_guard239_selected_test.go)" = d7693aad14f57af3974aae0b13b272167160c2c3
sha256sum -c "$out/inputs-preflight.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh owner243/zeros3.go 6f5741f0d18cad7c1c7cc4a8ace186d51525c23b studies/5047 '^TestPuffinDeletionVector5047$' producer_guard239_selected_test.go owner_helpers1467_test.go "$out"
