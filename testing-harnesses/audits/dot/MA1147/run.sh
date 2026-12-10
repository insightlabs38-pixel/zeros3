#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
base="$PWD/recovery-df67/src"
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(git hash-object "$base/zeros3.go")" = 69fe59f69f83f946e624d04e9aa0627115785280
test "$(cat ma1132/run.exit)" = 0
test "$(cat ma1140/run.exit)" = 0
test "$(cat ma1145/run.exit)" = 0
cp "$base"/{go.mod,*.go} ma1147/src/

cp ma1132/src/{ma1127_helpers_test,ma1132_test}.go ma1147/src/
cp ma1145/src/ma1145_test.go ma1147/src/
python3 ma1147/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1147/tmp"
gofmt -w ma1147/src/{zeros3,ma1127_helpers_test,ma1132_test,ma1145_test,ma1147_promote_test}.go
cp ma1147/src/zeros3.go ma1147/tmp/before.go
(cd ma1147/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1147/raw/stamp.log 2>&1
for f in ma1147/src/zeros3.go ma1147/tmp/before.go;do sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$f" >"${f%.go}.nostamp";done
if ! cmp ma1147/{src/zeros3,tmp/before}.nostamp;then
 diff -u ma1147/tmp/before.nostamp ma1147/src/zeros3.nostamp >ma1147/raw/non-source-stamp-diff.txt || :
 exit 11
fi
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1147/src/zeros3.go >ma1147/priced-fifo-sparse-sized-df6768.patch || [ "$?" = 1 ]
mkdir -p ma1147/reconstructed
cp "$base/zeros3.go" ma1147/reconstructed/
patch --batch --fuzz=0 -p1 -d ma1147/reconstructed <ma1147/priced-fifo-sparse-sized-df6768.patch >ma1147/raw/zero-fuzz.log
cmp ma1147/{src,reconstructed}/zeros3.go
sha256sum "$base/zeros3.go" ma1147/{src,reconstructed}/zeros3.go >ma1147/raw/source-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1147/src/{zeros3,ma1127_helpers_test,ma1132_test,ma1145_test,ma1147_promote_test}.go)"
cd ma1147/src
pat='^Test(MA1147SignedSparseDescriptors|MA1147StaleRootCannotPromote|MA1145BoundedReadShape|MA1145KnownSizeSigned|MA1132PricedRootIncarnation|DF45ProducerIdentity)$'
run_phase focused ../raw/focused.log go test -short -v -run "$pat" -count=1 -timeout=150s
run_phase race ../raw/race.log go test -race -short -v -run "$pat" -count=1 -timeout=175s
grep -q '^--- PASS: TestMA1147SignedSparseDescriptors ' ../raw/focused.log
grep -q '^--- PASS: TestMA1147SignedSparseDescriptors ' ../raw/race.log
printf '0\n' >../run.exit
