#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p lr332/tmp
export TMPDIR="$r/lr332/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
test "$(df -Pk "$TMPDIR"|awk 'END{print $4}')" -gt 2097152
df -T "$TMPDIR" >lr332/filesystem.txt
(cd lr332/source;go test -tags=f25lab -c -o ../native.test)>lr332/compile.log 2>&1
for f in curl nginx jq;do
 (cd lr332/source; F25_MANIFEST="$r/lr330/$f.manifest" F25_STAGES=ogc F25_POLICY=deep ../native.test -test.v -test.run '^TestLR332NativePrune$' -test.count=1)> "lr332/$f.log" 2>&1
done
