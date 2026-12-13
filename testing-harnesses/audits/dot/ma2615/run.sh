#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2615/run.exit ]||exit 0
for q in ma2601 ma2602 ma2605 ma2607;do test "$(cat "$q/run.exit")" = 0;done
base="$PWD/ma2508/tmp/base"
o="$PWD/ma2601/original/zeros3.go"
t0="$PWD/ma2601/src/zeros3.go"
test "$(git hash-object "$o")" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
test "$(git hash-object "$t0")" = "$(cat ma2601/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2615/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2615/src/;done
cp ma2601/original/zeros3_df88_test.go ma2601/src/{ma2594_test,ma2596_test,ma2597_test,ma2599_test}.go ma2602/ma2602_test.go ma2607/ma2607_test.go ma2615/src/
python3 ma2602/patch.py "$t0" ma2615/tmp/large-head.go
python3 ma2605/patch.py ma2615/tmp/large-head.go ma2615/tmp/plus-gate.go
python3 ma2607/patch.py ma2615/tmp/plus-gate.go ma2615/src/zeros3.go
gofmt -w ma2615/src/zeros3.go
cp ma2615/src/zeros3.go ma2615/tmp/engine-unstamped.go
map="$PWD/ma2510/tmp/srcmap.py"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
up="$PWD/ma2567/tmp/official-updater"
test -x "$up"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2615/src/zeros3.go "$map");$GOMAXPROCS"
(cd ma2615/src;python3 "$map" zeros3.go)
(cd ma2615/src;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$up" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=120s)
python3 - ma2615/tmp/engine-unstamped.go ma2615/src/zeros3.go <<'PY' >ma2615/raw/stamp-check.txt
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
git hash-object ma2615/src/zeros3.go >ma2615/raw/engine.blob
E=0;diff -u --label a/zeros3.go --label b/zeros3.go "$o" ma2615/src/zeros3.go >ma2615/df88-recovery-verify-sealed.patch||E=$?
test "$E" = 1
cp "$o" "$tmp/zeros3.go";patch --batch --fuzz=0 -d "$tmp" -p1 <ma2615/df88-recovery-verify-sealed.patch
cmp "$tmp/zeros3.go" ma2615/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2615/src/{zeros3,zeros3_df88_test,ma2594_test,ma2596_test,ma2597_test,ma2599_test,ma2602_test,ma2607_test}.go);$GOMAXPROCS"
cd ma2615/src
run_phase focus ../raw/focus.log go test -short -v -run '^(TestDF45ProducerIdentity|TestMA2594SameETagAmbiguousDirectoryCommit|TestMA2596LegacyAmbiguousDirectoryCommit|TestMA2596DirectorySameETagDifferentMetadata|TestMA2597MutationDuringUploadFallback|TestMA2599UploadRecoveryKeepsDestinationGeneration|TestMA2602SignedResyncOverBodyLimit|TestMA2607WholeGroupProspectiveWindows|TestDF88WholeWindowsEqualOnePlan|TestDF88WholeDamageBetweenReads|TestDF88BodyProofsWithinBudget|TestDF88DirSyncUploadFailureAccounting)$' -count=1 -timeout=225s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2594SameETagAmbiguousDirectoryCommit|TestMA2597MutationDuringUploadFallback|TestMA2599UploadRecoveryKeepsDestinationGeneration|TestMA2602SignedResyncOverBodyLimit|TestDF88WholeWindowsEqualOnePlan|TestDF88BodyProofsWithinBudget)$' -count=1 -timeout=210s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
printf '0\n' >../run.exit
