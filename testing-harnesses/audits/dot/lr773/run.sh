#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f lr773/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2601/original/zeros3.go)" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
test "$(git hash-object ma2601/original/zeros3_df88_test.go)" = 5053b11312a3025d87bb143752813f1dd94ab7ce
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/lr773/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" lr773/src/;done
cp ma2601/original/zeros3.go ma2601/original/zeros3_df88_test.go lr769/lr769_test.go lr772/lr772_test.go lr773/lr773_test.go lr773/src/
gofmt -w lr773/src/lr773_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr773/src/{zeros3,zeros3_df88_test,lr769_test,lr772_test,lr773_test}.go);$GOMAXPROCS"
cd lr773/src
run_phase focus ../raw/focus.log go test -short -v -run '^TestLR773CompetingProofsAtOneCommittedCut$' -count=1 -timeout=205s
test "$(grep -c 'LR773 profile=' ../raw/focus.log)" = 4
run_phase race ../raw/race.log go test -race -short -v -run '^TestLR773CompetingProofsAtOneCommittedCut$' -count=1 -timeout=205s
printf '0\n' >../run.exit
