#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
test ! -f ma2665/run.exit || exit 0
base="$r/ma2508/tmp/base"; original="$r/ma2658/src/zeros3.go"
test "$(git hash-object "$original")" = 344741835c6bc6940fc14c92275758a88a195155
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2665/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2665_CURL="$r/lr735/fixture/curl-8.24.0.tar.gz"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2665/src/;done
gofmt -w ma2665/local_probe_test.go
cp ma2665/local_probe_test.go ma2601/original/zeros3_df88_test.go ma2665/src/
python3 ma2665/generate.py "$original" ma2665/clean.go candidate
gofmt -w ma2665/clean.go
(diff -u --label a/zeros3.go --label b/zeros3.go "$original" ma2665/clean.go || [[ $? == 1 ]]) >ma2665/avoid-unused-remote-config.patch
git hash-object ma2665/clean.go >ma2665/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2665/{generate.py,clean.go,local_probe_test.go} ma2665/src/zeros3_df88_test.go "$original" "$MA2665_CURL");$GOMAXPROCS"
python3 ma2665/generate.py "$original" ma2665/src/zeros3.go control observe
(cd ma2665/src;run_phase stock ../raw/stock.log env MA2665_ARM=stock go test -short -v -run '^TestMA2665CrossRootLocalReadsDontCreateRemoteClient$' -count=3 -timeout=75s)
python3 ma2665/generate.py "$original" ma2665/src/zeros3.go candidate observe
cd ma2665/src
tests='^(TestMA2665CrossRootLocalReadsDontCreateRemoteClient|TestDF55DeepVerifyIndependentOfRemoteCache|TestDF88WarmRestartAfterReadahead|TestDF88WholeWindowsEqualOnePlan)$'
run_phase focus ../raw/focus.log env MA2665_ARM=trial go test -short -v -run "$tests" -count=3 -timeout=120s
run_phase race ../raw/race.log env MA2665_ARM=trial go test -race -short -v -run "$tests" -count=1 -timeout=160s
printf '0\n' >../run.exit
