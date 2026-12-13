#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2708/run.exit || exit 0
test "$(cat ma2707/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2707/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2707/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2708/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2708/src/;done
test "$(cat ma2700/run.exit)" = 0
export MA2708_CMAKE="$r/lr735/fixture/cmake-4.3.5.tar.gz"
export MA2708_BEFORE="$r/ma2700/tmp/build-amd64" MA2708_AFTER="$r/ma2707/tmp/build-amd64"
export MA2708_RESULT="$r/ma2708/raw/paired.json"
cp "$source" ma2708/src/zeros3.go
gofmt -w ma2708/paired_bundle_cli_test.go
cp ma2708/paired_bundle_cli_test.go ma2708/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2708/src/{zeros3.go,paired_bundle_cli_test.go} "$MA2708_BEFORE" "$MA2708_AFTER" "$MA2708_CMAKE");$GOMAXPROCS"
cd ma2708/src
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA2708PairedBundleCLIs$' -count=1 -timeout=255s
python3 ../summarize.py "$MA2708_RESULT" >../raw/summary.json
printf '0\n' >../run.exit
