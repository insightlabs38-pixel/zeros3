#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(cat ma1149/run.exit)" = 0
test "$(cat ma1125/run.exit)" = 0
test "$(sha256sum ma1125/src/zeros3.go | cut -d' ' -f1)" = 24367e41e2c92f09fcd8331b5496aa338c5c57c949b98aba52d266a405059cec
sha256sum -c ma1149/raw/input-pins.txt
cp recovery-df67/src/{go.mod,*.go} ma1150/src/
cp ma1125/src/ma1125_test.go ma1150/src/
python3 ma1150/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1150/tmp"
gofmt -w ma1150/src/{zeros3,ma1150_test}.go
cp ma1150/src/zeros3.go ma1150/tmp/before.go
(cd ma1150/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1150/raw/stamp.log 2>&1
for f in ma1150/src/zeros3.go ma1150/tmp/before.go;do sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$f" >"${f%.go}.nostamp";done
cmp ma1150/{src/zeros3,tmp/before}.nostamp
for f in ma1150/src/zeros3.go ma1125/src/zeros3.go; do sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$f" >"${f%.*}.sums";done
diff -u ma1125/src/zeros3.sums ma1150/src/zeros3.sums >ma1150/raw/producer-key-diff.log || [ "$?" = 1 ]
diff -u --label a/zeros3.go --label b/zeros3.go ma1125/src/zeros3.go ma1150/src/zeros3.go >ma1150/sst-serving-trailer-compaction-after-ma1125.patch || [ "$?" = 1 ]
mkdir -p ma1150/reconstructed
cp ma1125/src/zeros3.go ma1150/reconstructed/
patch --batch --fuzz=0 -p1 -d ma1150/reconstructed <ma1150/sst-serving-trailer-compaction-after-ma1125.patch >ma1150/raw/zero-fuzz.log
cmp ma1150/{src,reconstructed}/zeros3.go
sha256sum ma1125/src/zeros3.go ma1150/{src,reconstructed}/zeros3.go >ma1150/raw/source-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1150/src/{zeros3,ma1125_test,ma1150_test}.go);$(cat ma1149/raw/input-pins.txt)"
cd ma1150/src
pat='^Test(MA1125SixProjectedRecipes|MA1150ExactTrailerModes|MA1150FlushTrailerHoldout|DF45ProducerIdentity)$'
run_phase focused ../raw/focused.log go test -short -v -run "$pat" -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run "$pat" -count=1 -timeout=215s
grep -q '^--- PASS: TestMA1150FlushTrailerHoldout ' ../raw/focused.log
grep -q '^--- PASS: TestMA1150FlushTrailerHoldout ' ../raw/race.log
printf '0\n' >../run.exit
