#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_SELECT5039=/tmp/zs-select5039 ZS_SELECT5040=/tmp/zs-select5040 ZS_SELECT5055=/tmp/zs-select5055 ZS_PARQUET5035=/tmp/zs-parquet5035 ZS_SELECT5039_ORACLE="$r/studies/5039/out/reference.jsonl"
mkdir -p "$GOCACHE" "$TMPDIR" "$ZS_SELECT5055"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5055/out
if test -f "$out/qualification.exit" && test "$(cat "$out/qualification.exit")" != 0;then exit "$(cat "$out/qualification.exit")";fi
test "$(git hash-object owner243/zeros3.go)" = 6f5741f0d18cad7c1c7cc4a8ace186d51525c23b
test "$(git hash-object studies/5055/native.patch)" = "$(cat "$out/patch-blob.txt")"
sha256sum -c "$out/inputs-preflight.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
if ! test -f "$out/qualification.exit";then
 bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh owner243/zeros3.go 6f5741f0d18cad7c1c7cc4a8ace186d51525c23b studies/5055 '^TestParquetAdaptive(Codec|MultiPage)5055$' producer_guard239_selected_test.go owner_helpers1467_test.go "$out"
fi
if ! test -f "$out/external.exit";then
 set +e
 python studies/5055/verify.py "$ZS_SELECT5039" "$ZS_SELECT5055" > "$out/external.jsonl" 2> "$out/external-error.txt"
 rc=$?;echo "$rc" > "$out/external.exit";exit "$rc"
fi
exit "$(cat "$out/external.exit")"
