#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/kin1555-study";D="$W/fixture-tmp-1555-final/src"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1555 TMPDIR=/tmp/zs-runtime1555
cd "$D";set +e
GOGC=90 go test -run '^$' -fuzz '^FuzzBacklogCompiledHint1555$' -fuzztime=30s -parallel=2 *.go > "$Q/fuzz.txt" 2>&1;r=$?;echo "$r" > "$Q/fuzz.exit";exit "$r"
