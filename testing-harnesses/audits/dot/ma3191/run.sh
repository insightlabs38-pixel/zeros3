#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3191/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2400000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3191/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2500MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3191/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3191/src/$n";done
test ! -L ma3191/src/zeros3.go
python3 ma3191/generate.py ma3121/upstream/zeros3.go ma3191/src/zeros3.go
cp ma3191/native_test.go ma3191/src/audit_cache_reader_test.go
sha256sum -c lr871/archive-inputs.sha256
export MA3191_ROOT="$r"
cd ma3191/src
gofmt -w zeros3.go audit_cache_reader_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_cache_reader_test.go ../../lr871/archive-inputs.sha256);$GOMAXPROCS"
grep -q -- '--- PASS: TestMA3191WarmGraph/curl' ../raw/initial-curl-proof.log
grep -q -- '--- PASS: TestMA3191StandardWarmCache' ../raw/initial-curl-proof.log
run_phase holdout ../raw/holdout.log go test -short -v -run '^TestMA3191WarmGraph$/^libarchive$' -count=1 -timeout=340s
grep -h 'MA3191_RESULT' ../raw/{initial-curl-proof,holdout}.log >../raw/measurements.txt
test "$(wc -l <../raw/measurements.txt)" = 16
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3191StandardWarmCache$' -count=1 -timeout=340s
printf '0\n' >../run.exit
