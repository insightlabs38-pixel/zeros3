#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/xz-arch-slice.XXXXXX");trap 'rm -rf "$w"' EXIT
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
export GOCACHE=/tmp/zs-resume/cache GOMAXPROCS=2 GOTOOLCHAIN=local GOPROXY=off
cp /tmp/zs-base235/zeros3.go "$w/full.go"
for n in 3539 3523 3525;do
 test "$(cat studies/$n/out/qualification.exit)" = 0
 (cd "$w";patch --fuzz=0 -p1 full.go < /tmp/zs-resume/studies/$n/out/candidate.patch)
 test "$(git hash-object "$w/full.go")" = "$(cat studies/$n/out/final-engine.txt)"
done
python studies/3627/materialize.py "$w/full.go"
(cd "$w";patch --fuzz=0 -p1 full.go < /tmp/zs-resume/studies/3627/native.patch)
git hash-object "$w/full.go" >studies/3627/out/candidate-engine.txt
"$go" build -o "$w/extract" studies/3622/extract.go
"$w/extract" "$w/full.go" "$w/slice.go" n5XZSingle >studies/3627/out/extract.txt 2>&1
cp studies/3627/regression_test.go "$w/"
(cd "$w";"$go" test -v slice.go regression_test.go) >studies/3627/out/standalone.txt 2>&1
