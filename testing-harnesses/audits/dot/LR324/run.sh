#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD";d="$(dirname "$r")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
test "$(df -Pk . | awk 'END{print $4}')" -gt 2097152
(cd lr324/source;go test -tags=f25lab -c -o ../native.test)>lr324/compile.log 2>&1
for cohort in curl-changed curl-broad nginx-broad;do
 for policy in deep strong;do
  (cd lr324/source; F25_MANIFEST="$r/lr324/$cohort.manifest" F25_STAGES=ogc F25_POLICY="$policy" F25_DUMP="$r/lr324/$cohort-$policy" ../native.test -test.v -test.run '^TestF25Lab$' -test.count=1) >"lr324/$cohort-$policy.log" 2>&1
 done
done
