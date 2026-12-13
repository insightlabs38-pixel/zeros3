#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2634/run.exit ]||exit 0
for q in ma2622 ma2627 ma2629 ma2631 ma2637;do test "$(cat "$q/run.exit")" = 0;done
# Only disposable old artifacts in this campaign's own Go cache.
free="$(df -Pm . | awk 'NR==2 {print $4}')"
if (( free < 3800 )); then
 find "$d/cache" -xdev -type f -mmin +35 \( -name '*-d' -o -name '*-a' \) -delete
fi
base="$PWD/ma2508/tmp/base"
o="$PWD/ma2622/src/zeros3.go"
test "$(git hash-object "$o")" = 32f927e5b3d77ee3ae703a93dfe0b6739fbc9627
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2634/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2634/src/;done
cp ma2601/original/zeros3_df88_test.go ma2601/src/{ma2594_test,ma2597_test,ma2599_test}.go ma2626/ma2596_test.go ma2602/ma2602_test.go ma2607/ma2607_test.go ma2611/ma2611_test.go ma2634/src/
cp ma2625/ma2625_test.go ma2627/ma2627_test.go ma2629/ma2629_test.go ma2581/ma2581_test.go ma2587/ma2587_test.go ma2634/src/
cp ma2634/ma2634_test.go ma2637/ma2637_test.go ma2634/src/
bash ma2634/combine.sh
gofmt -w ma2634/src/{zeros3,ma2634_test,ma2637_test}.go
cp ma2634/src/zeros3.go ma2634/tmp/engine-unstamped.go
map="$PWD/ma2510/tmp/srcmap.py"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
up="$PWD/ma2567/tmp/official-updater"
test -x "$up"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2634/src/zeros3.go "$map");$GOMAXPROCS"
if cmp -s ma2634/tmp/engine-unstamped.go ma2634/tmp/stamp-input.go &&
   sha256sum -c --status ma2634/tmp/stamp-result.sha256 2>/dev/null; then
 cp ma2634/tmp/stamp-result.go ma2634/src/zeros3.go
else
 # A log receipt alone cannot restore a generated source mutation.
 rm -f ma2634/raw/stamp.log.stamp.sha256
 (cd ma2634/src;python3 "$map" zeros3.go)
 (cd ma2634/src;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$up" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=120s)
 cp ma2634/tmp/engine-unstamped.go ma2634/tmp/stamp-input.go
 cp ma2634/src/zeros3.go ma2634/tmp/stamp-result.go
 sha256sum ma2634/tmp/stamp-result.go >ma2634/tmp/stamp-result.sha256
fi
python3 - ma2634/tmp/engine-unstamped.go ma2634/src/zeros3.go <<'PY' >ma2634/raw/stamp-check.txt
import re,sys
from pathlib import Path
a,b=[Path(x).read_text() for x in sys.argv[1:]]
def norm(s):
 s=re.sub(r"(// Source map\n(?:.*\n)*?)(?=// =+\n)","// Source map\n",s,count=1)
 return re.sub(r"(// BEGIN rgProducerSource\n).*?(\n// END rgProducerSource)",r"\1\2",s,flags=re.S)
assert norm(a)==norm(b)
assert a!=b
print("only generated source map and source stamp changed; all producer sums unchanged")
PY
git hash-object ma2634/src/zeros3.go >ma2634/raw/engine.blob
E=0;diff -u --label a/zeros3.go --label b/zeros3.go "$o" ma2634/src/zeros3.go >ma2634/df88-guard-sealed-addon.patch||E=$?
test "$E" = 1
cp "$o" "$tmp/zeros3.go";patch --batch --fuzz=0 -d "$tmp" -p1 <ma2634/df88-guard-sealed-addon.patch
cmp "$tmp/zeros3.go" ma2634/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2634/src/{zeros3,zeros3_df88_test,ma2594_test,ma2596_test,ma2597_test,ma2599_test,ma2602_test,ma2607_test,ma2611_test,ma2625_test,ma2627_test,ma2629_test,ma2581_test,ma2587_test,ma2634_test,ma2637_test}.go);$GOMAXPROCS"
cd ma2634/src
run_phase focus ../raw/focus.log go test -short -v -run '^(TestDF45ProducerIdentity|TestMA2594SameETagAmbiguousDirectoryCommit|TestMA2596LegacyAmbiguousDirectoryCommit|TestMA2597MutationDuringUploadFallback|TestMA2599UploadRecoveryKeepsDestinationGeneration|TestMA2602SignedResyncOverBodyLimit|TestMA2607WholeGroupProspectiveWindows|TestDF88WholeWindowsEqualOnePlan|TestDF88WholeDamageBetweenReads|TestDF88BodyProofsWithinBudget|TestMA2611BodyProofCapsInventory|TestDF88DirSyncUploadFailureAccounting|TestMA2625RestoreWhileReplyIsLost|TestMA2627AtomicSourceReplacementWithSameTimestamp|TestMA2629PointRestorePrecondition|TestMA2634AuthorityImportRejectsRestoredGeneration|TestMA2637NativeReplicaPreservesNewerGeneration|TestMA2581TransferInputValidDescriptor|TestMA2587ProvisionalSourceSizeBoundsScan|TestDF88DirSyncReleasesPlansUnderSkew|TestDF88DirSyncAmbiguousCommit)$' -count=1 -timeout=225s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2625RestoreWhileReplyIsLost|TestMA2627AtomicSourceReplacementWithSameTimestamp|TestMA2629PointRestorePrecondition|TestMA2634AuthorityImportRejectsRestoredGeneration|TestMA2637NativeReplicaPreservesNewerGeneration|TestMA2581TransferInputValidDescriptor|TestMA2587ProvisionalSourceSizeBoundsScan|TestDF88DirSyncUploadFailureAccounting|TestDF88BodyProofsWithinBudget|TestMA2611BodyProofCapsInventory|TestMA2602SignedResyncOverBodyLimit|TestDF88DirSyncAmbiguousCommit)$' -count=1 -timeout=210s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
printf '0\n' >../run.exit
