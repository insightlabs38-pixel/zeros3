#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
test "$(cat ma1172/run.exit)" = 0
cp "$base"/{go.mod,*.go} ma1174/src/
cp ma1174/receipt_test.go ma1174/src/ma1174_test.go
sha256sum -c ma1171/raw/archives.sha256
sha256sum -c lr430/raw/archives.sha256
python3 ma1174/generate.py

export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1174/tmp"
gofmt -w ma1174/src/{zeros3,ma1174_test}.go
cp ma1174/src/zeros3.go ma1174/tmp/before.go
(cd ma1174/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1174/raw/stamp.log 2>&1
for f in ma1174/src/zeros3.go ma1174/tmp/before.go;do sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$f" >"${f%.go}.nostamp";done
cmp ma1174/{src/zeros3,tmp/before}.nostamp
for f in ma1174/src/zeros3.go "$base/zeros3.go";do sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$f" >"${f%.go}.sums";done
diff -u "$base/zeros3.sums" ma1174/src/zeros3.sums >ma1174/raw/producer-key-diff.log || [ "$?" = 1 ]
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1174/src/zeros3.go >ma1174/cover-scratch-df6970.patch || [ "$?" = 1 ]
mkdir -p ma1174/reconstructed
cp "$base/zeros3.go" ma1174/reconstructed/
patch --batch --fuzz=0 -p1 -d ma1174/reconstructed <ma1174/cover-scratch-df6970.patch >ma1174/raw/zero-fuzz.log
cmp ma1174/{src,reconstructed}/zeros3.go
sha256sum recovery-df6970/src/zeros3.go ma1174/{src,reconstructed}/zeros3.go >ma1174/raw/source-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1174/src/{zeros3,ma1174_test}.go)"
cd ma1174/src
run_phase focused ../raw/focused.log go test -short -v -run '^Test(DF45ProducerIdentity|DF20RepackMinBenefit|DF47PresetKeep|C13PresetPackAdmissionAndReopen|C13PresetPackPublication|MA1174CoverScratch|MA1174ContextExactness)$' -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(DF45ProducerIdentity|DF20RepackMinBenefit|DF47PresetKeep|C13PresetPackAdmissionAndReopen|C13PresetPackPublication|MA1174CoverScratch|MA1174ContextExactness)$' -count=1 -timeout=240s
grep -q '^--- PASS: TestMA1174CoverScratch ' ../raw/focused.log
grep -q '^--- PASS: TestMA1174CoverScratch ' ../raw/race.log
printf '0\n' >../run.exit
