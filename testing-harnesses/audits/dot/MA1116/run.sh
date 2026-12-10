#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1116/run.exit ] && [ "$(cat ma1116/run.exit)" = 0 ] && grep -q "^--- PASS: TestMA1116ServingCompact " ma1116/raw/focused.log && grep -q "^--- PASS: TestMA1116ServingCompact " ma1116/raw/race.log;then exit 0;fi
exit_path="$PWD/ma1116/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1115/run.exit)" = 0
test "$(cat ma1103/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1116/tmp"
cp ma879/pristine/*_test.go ma1116/src/
cp df6566/pristine/{go.mod,*_test.go} ma1116/src/
cp ma1116/receipt_test.go ma1116/src/ma1116_test.go
key="$(sha256sum ma1115/src/zeros3.go ma1115/projected_test.go ma1116/generate.py)"
if [ ! -f ma1116/src/zeros3.go ] || [ ! -f ma1116/raw/source.key ] || [ "$(cat ma1116/raw/source.key)" != "$key" ];then
 python3 ma1116/generate.py
 gofmt -w ma1116/src/zeros3.go
 cp ma1116/src/zeros3.go ma1116/tmp/before.go
 (cd ma1116/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=115s)>ma1116/raw/stamp.log 2>&1
 for f in ma1116/src/zeros3.go ma1116/tmp/before.go;do sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$f" >"${f%.go}.nostamp";done
 cmp ma1116/{src/zeros3,tmp/before}.nostamp
 printf '%s\n' "$key" >ma1116/raw/source.key
fi
gofmt -w ma1116/src/ma1116_test.go
sha256sum ma863/data/{wide_plain,wide_snappy}.parquet ma1095/fixture/v2-brotli.parquet >ma1116/raw/input-pins.txt
diff -u --label a/zeros3.go --label b/zeros3.go ma1103/src/zeros3.go ma1116/src/zeros3.go >ma1116/projected-cache-after-ma1103.patch || [ "$?" = 1 ]
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1116/src/*.go ma1116/raw/input-pins.txt)"
cd ma1116/src
pat='^Test(MA1116(ServingCompact|ExplicitLayouts)|DF45ProducerIdentity)$'
run_phase focused ../raw/focused.log go test -short -v -run "$pat" -count=1 -timeout=150s
run_phase race ../raw/race.log go test -race -short -v -run "$pat" -count=1 -timeout=180s

grep -q "^--- PASS: TestMA1116ServingCompact " ../raw/focused.log
grep -q "^--- PASS: TestMA1116ExplicitLayouts " ../raw/focused.log
grep -q "^--- PASS: TestMA1116ServingCompact " ../raw/race.log
grep -q "^--- PASS: TestMA1116ExplicitLayouts " ../raw/race.log
