#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/relative3726-isolated.XXXXXX");trap 'rm -rf "$w"' EXIT
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
export GOCACHE=/tmp/zs-resume/cache GOMAXPROCS=2 GOTOOLCHAIN=local GOPROXY=off
cp /tmp/zs-base235/zeros3.go "$w/full.go"
(cd "$w";patch --fuzz=0 -p1 full.go </tmp/zs-resume/studies/3661/out/candidate.patch)
test "$(git hash-object "$w/full.go")" = "$(cat studies/3661/out/final-engine.txt)"
(cd "$w";patch --fuzz=0 -p1 full.go </tmp/zs-resume/studies/3726/native.patch)
git hash-object "$w/full.go" >studies/3726/out/candidate-engine.txt
"$go" build -o "$w/extract" studies/3622/extract.go
"$w/extract" "$w/full.go" "$w/slice.go" planRelativeClone,volNode,parseVolNode,VolumeGeometry,volRow,volFind >studies/3726/out/extract.txt 2>&1
cp studies/3726/isolated_reference.go.txt "$w/regression_test.go"
(cd "$w";"$go" test -v slice.go regression_test.go -run '^TestRelativeClonePlan3726$') >studies/3726/out/isolated.txt 2>&1
