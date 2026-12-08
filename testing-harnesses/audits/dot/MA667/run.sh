#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma667/tmp
export TMPDIR="$r/ma667/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma667/filesystem.txt
for ar in control:reference source:candidate control:alias; do
 pkg=${ar%:*};label=${ar#*:}
 (cd "ma667/$pkg";go test -v -run '^(TestMA667RankPressureExact|TestDF45ValueAdmission|TestDF45ProducerIdentity)$' -count=2)>"ma667/$label.log" 2>&1
done
