#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local GOPROXY=off PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-pysam4097-vendor"
w=$(mktemp -d "$base/zs-native-stage-tmp/tabix4110.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4097/experiment.py "$w/tbi" "$base/zs-tabix4097/dm6.ncbiRefSeq.gtf.gz" >"$w/tbi.json";cmp studies/4097/out/result.json "$w/tbi.json"
python studies/4106/experiment.py "$w/csi" "$base/zs-tabix4097/dm6.ncbiRefSeq.gtf.gz" >"$w/csi.json";cmp studies/4106/out/result.json "$w/csi.json"
{ printf 'package main\nimport("bufio";"bytes";"compress/gzip";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"slices";"sort";"strconv")\n';sed -n '/^type tabBlock4098 struct/,/^type tabCursor4098 struct/{ /^type tabCursor4098 struct/d;p;}' studies/4098/regression_test.go;cat studies/4105/stub.go.txt studies/4110/implementation.go.txt; } >"$w/draft.go"
cp studies/4110/preflight_test.go "$w/";export ZS4110_TBI="$w/tbi" ZS4110_CSI="$w/csi"
(cd "$w";go test -v draft.go preflight_test.go)
