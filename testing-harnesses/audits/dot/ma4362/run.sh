#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
test "$(cat ma4356/run.exit)" = 0
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma4362/run.exit || exit 0
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
sha256sum -c lr1048/inputs.sha256
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zs-cmake-walk.XXXXXX)"
mkdir -p ma4362/tmp
disk="$(mktemp -d "$PWD/ma4362/tmp/tree.XXXXXX")"
trap 'rm -rf -- "$tmp" "$disk"' EXIT
mkdir -p ma4362/{src,raw} "$tmp/tree-with-representative-nested-project-source-paths"
export MA4362_TREE_TMPFS="$tmp/tree-with-representative-nested-project-source-paths" MA4362_TREE_CHECKOUT="$disk"
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false" GO111MODULE=off
python3 ma4362/prepare.py ma3984/upstream/zeros3.go ma4356/candidate-directory-relative-discovery-prefix.patch     ma4356/raw/engine.blob ma3446/fixture/cmake-4.3.6.tar.gz "$MA4362_TREE_TMPFS" "$MA4362_TREE_CHECKOUT"     ma4362/holdout.go.template ma4362/src/holdout_test.go
stat -f -c "%T" "$MA4362_TREE_TMPFS" "$MA4362_TREE_CHECKOUT" >ma4362/raw/filesystems.log
cd ma4362/src
gofmt -w holdout_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum holdout_test.go ../../lr1048/inputs.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -v -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -v -count=1 -timeout=200s
for p in focus race;do
 grep -q 'MA4362 exact real CMake path topology' "../raw/$p.log"
 test "$(grep -c 'MA4362 walk' "../raw/$p.log")" = 24
done
printf '0\n' >../run.exit
