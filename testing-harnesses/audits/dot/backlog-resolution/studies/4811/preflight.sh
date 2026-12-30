#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4792_ROOT="$base/zs-pg4792" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/pg4811.XXXXXX");trap 'rm -rf "$w"' EXIT
{ echo package main;echo 'import("bytes";"compress/flate";"io";"sync")';sed -n '137269,137299p;137986,138003p' /tmp/zs-base235/zeros3.go; } >"$w/owner.go"
cp studies/4811/reference_test.go "$w/"
set +e
(cd "$w";go test -v owner.go reference_test.go)>studies/4811/out/preflight.txt 2>studies/4811/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4811/out/preflight.exit;exit "$x"
