#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3093/run.exit || exit 0
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false" GOPROXY=off GOSUMDB=off
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
grep -q 'batch, q.q = batch\[:n:n\], batch\[n:\]' ma3044/upstream/zeros3.go
cp ma3093/retention_test.go ma3093/tmp/
cd ma3093/tmp
export AUDIT_INPUT_KEY="$(go version);$(sha256sum retention_test.go);$GOMAXPROCS"
run_phase retention ../raw/retention.log go test retention_test.go -run '^TestMA3093HiddenPrefix$' -v -count=1
grep -q 'MA3093 exact queue-tail retention controls=27' ../raw/retention.log
test "$(grep -c MA3093_CASE ../raw/retention.log)" = 27
printf '0\n' >../run.exit
