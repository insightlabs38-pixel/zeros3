#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_SNAPPY5048=/tmp/zs-snappy5048 ZS_SNAPPY5048_ORACLE="$r/studies/5048/out/source.jsonl"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5048/out
test "$(git hash-object owner243/zeros3.go)" = 6f5741f0d18cad7c1c7cc4a8ace186d51525c23b
test "$(git hash-object producer_guard243_test.go)" = 9a02db6a1c7d7f0f9a0a6da2ddec31ad8921948e
test "$(git hash-object producer_guard239_selected_test.go)" = d7693aad14f57af3974aae0b13b272167160c2c3
sha256sum -c "$out/inputs-preflight.sha256"
if test ! -f "$out/qualification.exit";then
 if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
 bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh owner243/zeros3.go 6f5741f0d18cad7c1c7cc4a8ace186d51525c23b studies/5048 '^TestParquetSnappyFragments5048$' producer_guard239_selected_test.go owner_helpers1467_test.go "$out"
fi
test "$(cat "$out/qualification.exit")" = 0
if test ! -f "$out/external.exit";then
 set +e;python studies/5048/verify.py "$ZS_SNAPPY5048" "$ZS_SNAPPY5048_ORACLE" >"$out/external.jsonl" 2>"$out/external-error.txt";rc=$?;echo "$rc" >"$out/external.exit";exit "$rc"
fi
exit "$(cat "$out/external.exit")"
