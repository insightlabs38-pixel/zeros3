#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2507/run.exit ] || exit 0
test "$(cat ma2505/run.exit)" = 0
test "$(cat ma2503/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2507/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2507/src/; done
rm -f ma2507/src/zeros3.go
cp "$base/zeros3.go" ma2507/src/
cp ma2503/ma2503_test.go ma2507/src/
python3 ma2507/clean.py ma2507/src/zeros3.go
gofmt -w ma2507/src/{zeros3,ma2503_test}.go
(cd ma2507/src; git hash-object zeros3.go; sha256sum zeros3.go)>ma2507/raw/candidate.hashes
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2507/src/zeros3.go || [[ $? == 1 ]]) >ma2507/df84-85-offline-snapshot-sweep-memory.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2507/df84-85-offline-snapshot-sweep-memory.patch
cmp "$tmp/zeros3.go" ma2507/src/zeros3.go
cd ma2507/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_test.go ma2503_test.go zeros3_fb11_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2503ExactPortableIdentity|FB11SnapshotPagesAndPortableCompatibility|FB11SnapshotPageSweepRandomized|SnapshotGC_CorruptDescriptorRefusesToSweep|SnapshotRestore_SourceDeletedThenGC_StillRestoresExactly)$' -count=1 -timeout=220s
test "$(grep -c '^--- PASS:' ../raw/focus.log)" = 5
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2503ExactPortableIdentity|FB11SnapshotPageSweepRandomized)$' -count=1 -timeout=220s
test "$(grep -c '^--- PASS:' ../raw/race.log)" = 2
printf '0\n' >../run.exit
