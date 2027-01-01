#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_COMPLEX4998="$r/fixtures/complex4998" ZS_COMPLEX5019_ORACLE="$r/studies/5019/out/source.jsonl"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5019/out
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
src="$r/replay4933/zeros3.go"
test "$(git hash-object "$src")" = f3200c5f9813542b52085d86d05bcacd4bc1c9a2
test "$(git hash-object studies/5019/native.patch)" = "$(cat "$out/patch-blob.txt")"
sha256sum -c "$out/inputs-preflight.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$src" f3200c5f9813542b52085d86d05bcacd4bc1c9a2 studies/5019 '^TestSparseComplexArchive(5019|Limits5019)$' producer_guard235_test.go owner_helpers1467_test.go "$out"
