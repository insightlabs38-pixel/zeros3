#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5073="$r" ZS_PQIDS5073="$r/studies/5073/out/oracle.jsonl"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5073/out
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
test "$(git hash-object owner243/zeros3.go)" = 6f5741f0d18cad7c1c7cc4a8ace186d51525c23b
test "$(git hash-object studies/5073/native.patch)" = "$(cat "$out/patch-blob.txt")"
sha256sum -c "$out/inputs-preflight.sha256"
sha256sum -c --quiet studies/5072/out/inputs.sha256
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh owner243/zeros3.go 6f5741f0d18cad7c1c7cc4a8ace186d51525c23b studies/5073 '^Test(ParquetSchemaFieldIDs|SchemaFieldIDAmbiguity)5073$' producer_guard239_selected_test.go owner_helpers1467_test.go "$out"
