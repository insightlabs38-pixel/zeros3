#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/vol-pair3723.XXXXXX");trap 'rm -rf "$w"' EXIT
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
export GOCACHE=/tmp/zs-resume/cache GOMAXPROCS=2 GOTOOLCHAIN=local GOPROXY=off
cp /tmp/zs-base235/zeros3.go "$w/full.go";test "$(git hash-object "$w/full.go")" = 1baf52aba7b0f17a40d9b176629462465becff13
(cd "$w";patch --fuzz=0 -p1 full.go < /tmp/zs-resume/studies/3723/native.patch)
git hash-object "$w/full.go" >studies/3723/out/candidate-engine.txt
"$go" build -o "$w/extract" studies/3622/extract.go
"$w/extract" "$w/full.go" "$w/slice.go" volPairDiff,volPairRepeatedTopology,volNode,parseVolNode,VolumeGeometry,volRow,volRowsDiffer >studies/3723/out/extract.txt 2>&1
cp studies/3723/large_holdout_test.go "$w/regression_test.go"
(cd "$w";"$go" test -v slice.go regression_test.go) >studies/3723/out/standalone.txt 2>&1
