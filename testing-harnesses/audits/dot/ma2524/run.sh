#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2524/run.exit ]||exit 0
test "$(cat ma2521/run.exit)" = 0
grep -q 'status=413' ma2521/raw/budget.log
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2524/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(git hash-object ma2510/src/zeros3.go)" = fd703424bb90b740a0d44b75da40b7fbad931b24
python3 ma2515/generate.py ma2510/src/zeros3.go ma2524/tmp/sets.go
python3 ma2521/generate.py ma2524/tmp/sets.go ma2524/tmp/typed.go
python3 ma2524/clean.py ma2524/tmp/typed.go ma2524/src/zeros3.go
for f in "$PWD"/ma2508/tmp/base/{go.mod,*_test.go};do ln -sf "$f" ma2524/src/;done
cp ma2515/ma2515_test.go ma2484/ma2484_test.go ma2491/ma2491_test.go ma2524/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json ma2524/src/{zeros3.go,ma2515_test.go,ma2484_test.go,ma2491_test.go});$GOMAXPROCS"
git hash-object ma2524/src/zeros3.go >ma2524/raw/engine.blob
(cd ma2524/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2515SameSetContracts|TestDF86ReplicationWindowsOverlap|TestDF86ReplicationWindowFailureFallsBack|TestDF86DirSyncWindowsMatchPerFile|TestMA2491LargeSignedCommitExactEncoding|TestMA2484CleanMixedRootProof)$' -count=1 -timeout=170s)
(cd ma2524/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2515SameSetContracts|TestDF86ReplicationWindowFailureFallsBack|TestDF86DirSyncWindowsMatchPerFile)$' -count=1 -timeout=160s)
printf '0\n' >ma2524/run.exit
