#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2741/run.exit || exit 0
test "$(cat ma2740/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2738/src/zeros3.go"
test "$(git hash-object "$owner")" = "$(cat ma2738/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2741/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2741_FIXTURE="$r/ma2740/tmp/base-8192"
test -f "$MA2741_FIXTURE/.ma2740-ready"
(cd "$MA2741_FIXTURE";sha256sum -c "$r/ma2740/raw/base-8192.files.sha256" >/dev/null)
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2741/src/;done
for f in ma2738/pack_id_test.go ma2740/publish_physical_test.go;do cp "$f" ma2741/src/;done
python3 ma2741/generate.py "$owner" ma2741/src/zeros3.go
gofmt -w ma2741/{outside_prefix_test.go,src/zeros3.go}
cp ma2741/outside_prefix_test.go ma2741/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2741/src/zeros3.go || [[ $? == 1 ]]) >ma2741/prepare-identity-prefix-outside-lock.patch
git hash-object ma2741/src/zeros3.go >ma2741/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2741/src/{zeros3.go,pack_id_test.go,outside_prefix_test.go,publish_physical_test.go,zeros3_test.go} ma2740/raw/base-8192.files.sha256);$GOMAXPROCS"
cd ma2741/src
tests='^(TestMA2741(PrefixAdoption|ConcurrentPackPublish)|TestMA2738(PackHintTransitions|NativeManyPackPublication)|TestB4(InFlightPutAcrossPass|OldReadersSurviveRetirement)|TestP3_SharedOpenerFindsSegmentDuringSeal|TestDF67AdoptedSegmentSeals)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=270s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=270s
printf '0\n' >../run.exit
