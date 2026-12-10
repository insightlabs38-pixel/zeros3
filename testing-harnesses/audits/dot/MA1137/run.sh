#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
base="$PWD/recovery-df67/src"
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(git hash-object "$base/zeros3.go")" = 69fe59f69f83f946e624d04e9aa0627115785280
test "$(cat ma1132/run.exit)" = 0
test "$(cat ma1136/run.exit)" = 0
cp "$base"/{go.mod,*.go} ma1137/src/
cp ma1127/receipt_test.go ma1137/src/ma1127_helpers_test.go
sed -e "s/newer.cost!=8804/newer.cost!=8828/" -e "s/total!=37008/total!=37104/" ma1132/receipt_test.go >ma1137/src/ma1132_test.go
python3 ma1137/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1137/tmp"
gofmt -w ma1137/src/{zeros3,ma1137_test,ma1127_helpers_test,ma1132_test}.go
cp ma1137/src/zeros3.go ma1137/tmp/before.go
(cd ma1137/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1137/raw/stamp.log 2>&1
for f in ma1137/src/zeros3.go ma1137/tmp/before.go;do sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$f" >"${f%.go}.nostamp";done
cmp ma1137/{src/zeros3,tmp/before}.nostamp
python3 ma1136/verify-stamps.py ma1137/tmp/before.go ma1137/src/zeros3.go >ma1137/raw/producer-keys.txt
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1137/src/zeros3.go >ma1137/scoped-root-fifo-sparse-df6768.patch || [ "$?" = 1 ]
mkdir -p ma1137/reconstructed
cp "$base/zeros3.go" ma1137/reconstructed/
patch --batch --fuzz=0 -p1 -d ma1137/reconstructed <ma1137/scoped-root-fifo-sparse-df6768.patch >ma1137/raw/zero-fuzz.log
cmp ma1137/{src,reconstructed}/zeros3.go
sha256sum "$base/zeros3.go" ma1137/{src,reconstructed}/zeros3.go >ma1137/raw/source-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1137/src/{zeros3,ma1137_test,ma1127_helpers_test,ma1132_test}.go)"
cd ma1137/src
pat='^Test(MA1132PricedRootIncarnation|MA1137(SignedSparseDescriptors|OffsetBeyondFourGiB|ProducerCacheTransition)|DF45ProducerIdentity)$'
run_phase focused ../raw/focused.log go test -short -v -run "$pat" -count=1 -timeout=150s
run_phase race ../raw/race.log go test -race -short -v -run "$pat" -count=1 -timeout=175s
grep -q '^--- PASS: TestMA1132PricedRootIncarnation ' ../raw/focused.log
grep -q '^--- PASS: TestMA1132PricedRootIncarnation ' ../raw/race.log
grep -q "^--- PASS: TestMA1137SignedSparseDescriptors " ../raw/focused.log
grep -q "^--- PASS: TestMA1137SignedSparseDescriptors " ../raw/race.log
printf '0\n' >../run.exit
