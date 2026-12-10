#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
base="$PWD/recovery-df67/src"
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(git hash-object "$base/zeros3.go")" = 69fe59f69f83f946e624d04e9aa0627115785280
test "$(cat ma1130/run.exit)" = 0
test "$(cat ma1131/run.exit)" = 0
cp "$base"/{go.mod,*.go} ma1132/src/
cp ma1127/receipt_test.go ma1132/src/ma1127_helpers_test.go
cp ma1132/receipt_test.go ma1132/src/ma1132_test.go
python3 ma1132/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1132/tmp"
gofmt -w ma1132/src/{zeros3,ma1132_test,ma1127_helpers_test}.go
cp ma1132/src/zeros3.go ma1132/tmp/before.go
(cd ma1132/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1132/raw/stamp.log 2>&1
for f in ma1132/src/zeros3.go ma1132/tmp/before.go;do sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$f" >"${f%.go}.nostamp";done
cmp ma1132/{src/zeros3,tmp/before}.nostamp
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1132/src/zeros3.go >ma1132/scoped-root-charge-and-fifo.patch || [ "$?" = 1 ]
mkdir -p ma1132/reconstructed
cp "$base/zeros3.go" ma1132/reconstructed/
patch --batch --fuzz=0 -p1 -d ma1132/reconstructed <ma1132/scoped-root-charge-and-fifo.patch >ma1132/raw/zero-fuzz.log
cmp ma1132/{src,reconstructed}/zeros3.go
sha256sum "$base/zeros3.go" ma1132/{src,reconstructed}/zeros3.go >ma1132/raw/source-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1132/src/{zeros3,ma1132_test,ma1127_helpers_test}.go)"
cd ma1132/src
pat='^Test(MA1132PricedRootIncarnation|DF45ProducerIdentity)$'
run_phase focused ../raw/focused.log go test -short -v -run "$pat" -count=1 -timeout=150s
run_phase race ../raw/race.log go test -race -short -v -run "$pat" -count=1 -timeout=175s
grep -q '^--- PASS: TestMA1132PricedRootIncarnation ' ../raw/focused.log
grep -q '^--- PASS: TestMA1132PricedRootIncarnation ' ../raw/race.log
printf '0\n' >../run.exit
