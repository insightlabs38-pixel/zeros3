#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/pg4815.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"compress/flate";"io";"sync")';sed -n '137269,137299p;137986,138003p' /tmp/zs-base235/zeros3.go; } >"$w/owner.go"
cp studies/4815/reference_test.go "$w/"
set +e
(cd "$w";ZS4815_ROOT="$base/zs-pg4792" ZS4815_MANIFEST=/tmp/zs-resume/studies/4792/out/source.json go test -v owner.go reference_test.go)>studies/4815/out/design.txt 2>studies/4815/out/design-error.txt
x=$?;echo "$x" >studies/4815/out/design.exit
(cd "$w";ZS4815_ROOT="$base/zs-pg4813" ZS4815_MANIFEST=/tmp/zs-resume/studies/4813/out/source.json go test -v owner.go reference_test.go)>studies/4815/out/holdout.txt 2>studies/4815/out/holdout-error.txt
y=$?;echo "$y" >studies/4815/out/holdout.exit
set -e;test "$x" = 0 && test "$y" = 0
