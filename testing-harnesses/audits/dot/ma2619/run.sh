#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2619/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2601/original/zeros3.go)" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
test "$(git hash-object ma2601/original/zeros3_df88_test.go)" = 5053b11312a3025d87bb143752813f1dd94ab7ce
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2619/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2619/src/;done
python3 ma2619/patch.py ma2604/src/zeros3.go ma2619/src/zeros3.go
cp ma2601/original/zeros3_df88_test.go ma2619/ma2619_test.go ma2619/src/
gofmt -w ma2619/src/{zeros3,ma2619_test}.go
git hash-object ma2619/src/zeros3.go >ma2619/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2619/src/{zeros3,zeros3_df88_test,ma2619_test}.go);$GOMAXPROCS"
cd ma2619/src
run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2619AuthorityActualSourceWire|TestDF88AuthorityPipelineEquivalent|TestDF88AuthorityPipelineLegacyDestination|TestDF88AuthorityPipelineConflictAndFailure)$' -count=1 -timeout=205s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2619AuthorityActualSourceWire|TestDF88AuthorityPipelineEquivalent|TestDF88AuthorityPipelineLegacyDestination|TestDF88AuthorityPipelineConflictAndFailure)$' -count=1 -timeout=180s
printf '0\n' >../run.exit
