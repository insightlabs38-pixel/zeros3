#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=1
w=$(mktemp -d "$TMPDIR/cdc3949.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/zs-sqlite-history3932-a" "$w/zs-keyed3946-a"
python studies/3932/experiment.py "$w/zs-sqlite-history3932-a" >"$w/sql.json";cmp studies/3932/out/result.json "$w/sql.json"
python studies/3946/experiment.py "$w/zs-sqlite-history3932-a" "$w/zs-keyed3946-a" >"$w/pq.json";cmp studies/3946/out/result.json "$w/pq.json"
python studies/3949/extract.py /tmp/zs-base235/zeros3.go "$w/stock.go";test "$(sha256sum "$w/stock.go"|cut -d' ' -f1)" = "$(cut -d' ' -f1 studies/3949/out/extracted.sha256)"
cp studies/3949/experiment.go "$w/"
(cd "$w";go build -o experiment *.go)
ZS3949_DATA="$w" ZS3949_ELF="$base/zs-dot.xdz0Ui/toolchain/go/bin/go" "$w/experiment" >"$w/reproduced.json"
cmp studies/3949/out/result.json "$w/reproduced.json"
