#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3382/upstream/zeros3.go)" = 379e2843c58b26c3a97af3799f458a923bb302ab
test ! -f ma3688/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma3688/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma3688/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$PWD"/ma3382/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3688/src/;done
python3 ma3688/generate.py ma3382/upstream/zeros3.go ma3688/src/zeros3.go
cp ma3688/ma3688_test.go ma3688/src/audit_history_prune_typed_test.go
cd ma3688/src
gofmt -w zeros3.go audit_history_prune_typed_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3382/owner-root.json zeros3.go audit_history_prune_typed_test.go);$GOMAXPROCS"
targets='^TestMA3688CachePressure$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=420s
run_phase race ../raw/race.log env MA3688_RACE=1 go test -short -race -v -run "$targets" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA3688 exact' "../raw/$p.log")" = 1;done
printf '0\n' >../run.exit
