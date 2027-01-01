#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/../..");cd "$r"
tool=/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go
d=$(mktemp -d);trap 'rm -rf -- "$d"' EXIT
cp studies/5293/cdf.go studies/5293/cdf_test.go studies/5294/header_test.go "$d/"
cd "$d"
ZS_CDF_ROOT5293="$r" GOCACHE=/tmp/zs-dec31-gocache GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 "$tool/bin/go" test -count=1 -v -run '^TestCDFHeaderPage5294$' cdf.go cdf_test.go header_test.go
