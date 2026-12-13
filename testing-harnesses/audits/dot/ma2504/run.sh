#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2504/run.exit ] || exit 0
. ./run-tools/run_phase.sh
base=recovery-df84-85-1e83878/zeros3.go
test "$(git hash-object "$base")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr735/fixture; sha256sum -c ../raw/archives.sha256)
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOMAXPROCS=2 PATH="$d/toolchain/go/bin:$PATH" GOFLAGS="-p=1 -buildvcs=false"
export MA2501_GZIP="$PWD/lr735/fixture/curl-8.24.0.tar.gz"
export MA2501_RAW="$PWD/ma2504/tmp/curl-8.24.0.tar"
gzip -dc "$MA2501_GZIP" >"$MA2501_RAW"
( cd ma2504; sha256sum -b tmp/curl-8.24.0.tar ) >ma2504/raw/uncompressed.sha256
python3 ma2501/generate.py "$base" ma2504/tmp/source.go
cp ma2504/read_test.go ma2504/tmp/read_test.go
cd ma2504
export AUDIT_INPUT_KEY="$(go version);$(sha256sum tmp/*.go "$MA2501_GZIP" "$MA2501_RAW");$GOMAXPROCS"
run_phase focus raw/focus.log go test -v -run '^TestMA2504GuardedExactAndReplacement$' -count=1 -timeout=80s tmp/source.go tmp/read_test.go
run_phase bench raw/bench.log go test -v -benchtime=90ms -run '^TestMA2504GuardedWarmLocalReads$' -count=1 -timeout=100s tmp/source.go tmp/read_test.go
test "$(grep -c 'MA2504 row' raw/bench.log)" = 80
printf '0\n' >run.exit
