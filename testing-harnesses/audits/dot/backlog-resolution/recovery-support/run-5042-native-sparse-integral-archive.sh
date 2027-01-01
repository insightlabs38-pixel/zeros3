#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_INTEGRAL5042="$r/fixtures/integral5042" ZS_INTEGRAL5042_ORACLE="$r/studies/5042/out/source.jsonl"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5042/out
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
src="$r/replay5019/zeros3.go"
test "$(git hash-object "$src")" = b5c0aa46f96f2db908a83a742b0d0c817e3d0813
test "$(git hash-object studies/5042/native.patch)" = "$(cat "$out/patch-blob.txt")"
sha256sum -c "$out/inputs-preflight.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$src" b5c0aa46f96f2db908a83a742b0d0c817e3d0813 studies/5042 '^TestSparseIntegral(Archive|Controls)5042$' producer_guard235_test.go owner_helpers1467_test.go "$out"
