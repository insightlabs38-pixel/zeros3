#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3782/upstream/zeros3.go)" = e2c932bf3eee8a0f2dc6aff50bfde26d0fc24d47
test "$(cat ma3782/run.exit)" = 0
test ! -f ma3804/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma3804/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma3804/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
export MA3804_ASSETS="$PWD/ma3790/tmp"
for f in "$PWD"/ma3782/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3804/src/;done
bash ma3790/build-fixture.sh >&2
python3 ma3804/generate.py ma3782/upstream/zeros3.go ma3804/src/zeros3.go
mkdir -p ma3804/src/testing-harnesses/testdata/i1c-git
ln -sfn "$PWD/ma3782/upstream/testing-harnesses/testdata/i1c-git/lab-git.json" ma3804/src/testing-harnesses/testdata/i1c-git/lab-git.json
cp ma3804/ma3804_test.go ma3804/src/audit_history_prune_typed_test.go
cd ma3804/src
gofmt -w zeros3.go audit_history_prune_typed_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3782/owner-root.json zeros3.go audit_history_prune_typed_test.go "$MA3804_ASSETS/receipt.sha256" testing-harnesses/testdata/i1c-git/lab-git.json);$GOMAXPROCS"
targets='^Test(MA3804GitReplayCopies|RepGitRecipeBoundaries)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log env MA3804_RACE=1 go test -short -race -v -run "$targets" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA3804 exact' "../raw/$p.log")" = 10;done
printf '0\n' >../run.exit
