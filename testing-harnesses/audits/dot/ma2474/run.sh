#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2474/run.exit ] || exit 0
test "$(cat ma2473/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2474/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2474/src/; done
rm -f ma2474/src/zeros3.go
cp "$base/zeros3.go" ma2474/src/
python3 ma2473/generate.py ma2474/src/zeros3.go
gofmt -w ma2474/src/zeros3.go
test "$(git hash-object ma2474/src/zeros3.go)" = "$(head -1 ma2473/raw/candidate.hashes)"
cp ma2474/ma2474_test.go ma2474/src/
python3 ma2474/generate.py ma2474/src/zeros3.go
gofmt -w ma2474/src/zeros3.go
(cd ma2474/src; git hash-object zeros3.go; sha256sum zeros3.go) >ma2474/raw/candidate.hashes
(diff -u --label a/zeros3.go --label b/zeros3.go "$PWD/ma2473/src/zeros3.go" ma2474/src/zeros3.go || [[ $? == 1 ]]) >ma2474/df84-85-sync-skip-roster.patch
cp "$PWD/ma2473/src/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2474/df84-85-sync-skip-roster.patch
cmp "$tmp/zeros3.go" ma2474/src/zeros3.go
cd ma2474/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_test.go ma2474_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2474UnchangedSignedPlanKeepsWire|DryRun_SingleObject_AllChunksPresent_AlreadyEquivalent|DryRun_SingleObject_EmptyObject|DryRun_SingleObject_DuplicateChunkReferences|DryRun_Recursive_SeveralObjectsAndCrossObjectReuse|DryRun_PredictionMatchesActualExecution_Recursive)$' -count=1 -timeout=195s
test "$(grep -c '^--- PASS:' ../raw/focus.log)" = 6
printf '0\n' >../run.exit
