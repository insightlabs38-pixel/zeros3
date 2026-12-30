#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOMAXPROCS=2 GOTOOLCHAIN=local
w=$(mktemp -d "$TMPDIR/mph4250.XXXXXX");trap 'rm -rf "$w"' EXIT
cp studies/4250/reference-main.go.txt "$w/main.go"
sed -n '/^type backup4249MPH struct/,/^func TestBacklogNativeBackupInventorySeek4249/{ /^func TestBacklogNativeBackupInventorySeek4249/d; p; }' studies/4249/regression_test.go >> "$w/main.go"
(cd "$w";go run main.go "$base/zs-dot.xdz0Ui/toolchain/go/src") > studies/4250/out/result.txt 2>studies/4250/out/error.txt
