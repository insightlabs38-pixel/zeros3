#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3131/run.exit || exit 0
test "$(cat ma3130/run.exit)" = 0
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3131/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA3131_FIXTURES="$r" ZEROS3_PACK_WINDOWS=0 ZEROS3_ARCHIVE_WORK_PRICE=""
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3131/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3131/src/$n";done
test ! -L ma3131/src/zeros3.go
sha256sum -c ma3131/fixtures.sha256
python3 ma3131/generate.py ma3121/upstream/zeros3.go ma3131/src/zeros3.go
cp ma3131/applied_test.go ma3131/src/audit_applied_test.go
cd ma3131/src
gofmt -w zeros3.go audit_applied_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_applied_test.go ../fixtures.sha256);$GOMAXPROCS"
for family in curl libarchive;do
  run_phase "$family" "../raw/$family.log" go test -short -v -run "^TestMA3131AppliedPacking$/^${family}$" -count=1 -timeout=460s
  test "$(grep -c "MA3131_LANE family=$family" "../raw/$family.log")" = 2
done
cat ../raw/{curl,libarchive}.log >../raw/applied.log
test "$(grep -c MA3131_LANE ../raw/applied.log)" = 4
printf '0\n' >../run.exit
