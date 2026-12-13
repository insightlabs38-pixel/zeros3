#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2577/run.exit ]||exit 0
test "$(cat ma2575/run.exit)" = 0
base="$PWD/ma2508/tmp/base"
preview="$PWD/ma2577/tmp/official-df88-test.go"
want=54aa714be0f3bfb19ecc7ca40045a0271ce68fac
if [ ! -s "$preview" ];then
 curl -fsSL --connect-timeout 15 --max-time 60 'https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/d393d9458c697d8c2afcfd906dfc45ae2dc21678/zeros3_df88_test.go' -o "$preview"
fi
test "$(git hash-object "$preview")" = "$want"
test "$(git hash-object ma2575/src/zeros3.go)" = "$(cat ma2575/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2577/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2577/src/;done
cp ma2575/src/zeros3.go ma2577/src/
cp "$preview" ma2577/src/zeros3_df88_test.go
git hash-object ma2577/src/{zeros3.go,zeros3_df88_test.go} >ma2577/raw/inputs.blobs
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2577/src/{zeros3.go,zeros3_df88_test.go});$GOMAXPROCS"
cd ma2577/src
run_phase owner ../raw/owner.log go test -short -v -run '^TestDF88' -count=1 -timeout=175s
run_phase race ../raw/race.log go test -race -short -v -run '^TestDF88(CloseAdmissionInProgress|CloseBoundsFailedRemote|CloseAfterShortResponses|SettleAndCloseConcurrent|WarmRestartAfterReadahead)$' -count=1 -timeout=175s
test "$(grep -c '^--- PASS: TestDF88' ../raw/owner.log)" = 7
test "$(grep -c '^--- PASS: TestDF88' ../raw/race.log)" = 5
printf '0\n' >../run.exit
