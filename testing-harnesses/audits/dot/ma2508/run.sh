#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2508/run.exit ] || exit 0
for id in 2486 2496 2503;do test "$(cat ma$id/run.exit)" = 0;done
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2508/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/ma2508/tmp/base"
if [ ! -s "$base/zeros3_df86_test.go" ];then
 python3 ma2508/restore-integration.py ma2502/integration-root-manifest.json recovery-df87-16a1be9 "$base" >ma2508/raw/root-receipt.json
fi
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2508/src/;done
rm -f ma2508/src/zeros3.go
cp "$base/zeros3.go" ma2508/src/
cp ma2483/ma2483_test.go ma2484/ma2484_test.go ma2491/ma2491_test.go ma2508/src/
for f in ma2486/df87-preview-proof-memory-and-warm-fill.patch ma2496/df84-85-sync-metadata-wire-bundle.patch ma2503/df84-85-snapshot-stream-identity.patch;do
 patch --batch --fuzz=0 -d ma2508/src -p1 <"$f"
done
(cd ma2508/src; git hash-object zeros3.go; sha256sum zeros3.go)>ma2508/raw/candidate.hashes
cd ma2508/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df86_test.go zeros3_df87_test.go ma2483_test.go ma2484_test.go ma2491_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2483CleanWarmAndColdPrefetch|MA2484CleanMixedRootProof|MA2491LargeSignedCommitExactEncoding|DF86DirSyncWindowsMatchPerFile|DF86ReplicationWindowsOverlap|DF86DirSyncSharedFailureFallsBackPerFile|DF87WholePlanCoversEveryReference|DF87WholeDamageAfterScanEqualsIncumbent|P4DeepVerifyParallelEqualsSerial|FB11SnapshotPagesAndPortableCompatibility)$' -count=1 -timeout=245s
test "$(grep -c '^--- PASS:' ../raw/focus.log)" = 10
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2484CleanMixedRootProof|MA2491LargeSignedCommitExactEncoding|DF86DirSyncWindowsMatchPerFile|P4DeepVerifyParallelEqualsSerial)$' -count=1 -timeout=235s
test "$(grep -c '^--- PASS:' ../raw/race.log)" = 4
printf '0\n' >../run.exit
