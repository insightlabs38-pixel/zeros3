#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
base="$PWD/recovery-df67/src"
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(git hash-object "$base/zeros3.go")" = 69fe59f69f83f946e624d04e9aa0627115785280
test "$(cat ma1134/run.exit)" = 0
test "$(cat ma1135/run.exit)" = 0
cp "$base"/{go.mod,*.go} ma1136/src/
cp ma1136/receipt_test.go ma1136/src/ma1136_test.go
python3 ma1136/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1136/tmp"
gofmt -w ma1136/src/{zeros3,ma1136_test}.go
cp ma1136/src/zeros3.go ma1136/tmp/before.go
(cd ma1136/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1136/raw/stamp.log 2>&1
for f in ma1136/src/zeros3.go ma1136/tmp/before.go;do sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$f" >"${f%.go}.nostamp";done
cmp ma1136/{src/zeros3,tmp/before}.nostamp
python3 ma1136/verify-stamps.py ma1136/tmp/before.go ma1136/src/zeros3.go >ma1136/raw/producer-keys.txt
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1136/src/zeros3.go >ma1136/sparse-virtual-offsets-df6768.patch || [ "$?" = 1 ]
mkdir -p ma1136/reconstructed
cp "$base/zeros3.go" ma1136/reconstructed/
patch --batch --fuzz=0 -p1 -d ma1136/reconstructed <ma1136/sparse-virtual-offsets-df6768.patch >ma1136/raw/zero-fuzz.log
cmp ma1136/{src,reconstructed}/zeros3.go
sha256sum "$base/zeros3.go" ma1136/{src,reconstructed}/zeros3.go >ma1136/raw/source-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1136/src/{zeros3,ma1136_test}.go)"
cd ma1136/src
pat='^Test(MA1136(SignedSparseDescriptors|OffsetBeyondFourGiB|ProducerCacheTransition)|DF45ProducerIdentity)$'
run_phase focused ../raw/focused.log go test -short -v -run "$pat" -count=1 -timeout=150s
run_phase race ../raw/race.log go test -race -short -v -run "$pat" -count=1 -timeout=175s
grep -q '^--- PASS: TestMA1136SignedSparseDescriptors ' ../raw/focused.log
grep -q '^--- PASS: TestMA1136SignedSparseDescriptors ' ../raw/race.log
grep -q "^--- PASS: TestMA1136OffsetBeyondFourGiB " ../raw/focused.log
grep -q "^--- PASS: TestMA1136OffsetBeyondFourGiB " ../raw/race.log
grep -q "^--- PASS: TestMA1136ProducerCacheTransition " ../raw/focused.log
grep -q "^--- PASS: TestMA1136ProducerCacheTransition " ../raw/race.log
printf '0\n' >../run.exit
