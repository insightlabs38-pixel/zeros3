#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2551/run.exit ]||exit 0
for stage in 2544 2548 2550;do test "$(cat ma$stage/run.exit)" = 0;done
test "$(grep -c 'MA2550 roots=' ma2550/raw/replicates.log)" = 12
base="$PWD/ma2508/tmp/base"
sealed="$PWD/ma2549/src/zeros3.go"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
test "$(git hash-object "$sealed")" = 2d0d916cd1ead0e6ed51473d7d7de923fdd72a8a
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2551/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
python3 ma2544/generate.py "$sealed" ma2551/tmp/ledger.go ma2551/tmp/old-ledger.go
python3 ma2548/generate.py ma2551/tmp/ledger.go ma2551/tmp/mask.go
python3 ma2550/generate.py ma2551/tmp/mask.go ma2551/src/zeros3.go ma2551/tmp/old-join.go
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2551/src/;done
cp ma2548/ma2548_test.go ma2551/src/
export MA2548_STORE="$(realpath -e -- "$(cat ma2498/tmp/fixture.path)")"
case "$MA2548_STORE" in "$PWD"/ma2498/tmp/store.*) ;; *) exit 2;; esac
test -d "$MA2548_STORE"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2541/raw/final-root.json ma2551/src/{zeros3.go,ma2548_test.go});$GOMAXPROCS"
git hash-object ma2551/src/zeros3.go >ma2551/raw/engine.blob
(cd ma2551/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2548CleanFixtureMembership|TestMA2548MaskBoundary|TestDF87WholeLogicalDamageEqualsIncumbent|TestDF87WholeDamageAfterScanEqualsIncumbent|TestDF86ReplicationWindowsOverlap|TestDF86DirSyncWindowsMatchPerFile)$' -count=1 -timeout=160s)
(cd ma2551/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestDF87WholeLogicalDamageEqualsIncumbent|TestDF87WholeDamageAfterScanEqualsIncumbent|TestDF86ReplicationWindowsOverlap)$' -count=1 -timeout=170s)
printf '0\n' >ma2551/run.exit
