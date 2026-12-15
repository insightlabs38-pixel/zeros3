#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3662/upstream/zeros3.go)" = eef6ce19277b07e3c3f2ecfdd416d5a4ce0cad5d
test "$(cat ma3770/run.exit)" = 0
test ! -f ma3772/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
python3 lr934/hydrate.py >&2
mkdir -p ma3772/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma3772/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$PWD"/ma3662/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3772/src/;done
cp ma3662/upstream/zeros3.go ma3772/src/zeros3.go
patch --batch --fuzz=0 --quiet ma3772/src/zeros3.go <ma3770/sealed-df106-107-bounded-orphan-zip-seek-units.patch
test "$(git hash-object ma3772/src/zeros3.go)" = "$(cat ma3770/raw/engine.blob)"
cp ma3772/ma3772_test.go ma3772/src/audit_history_prune_typed_test.go
cd ma3772/src
gofmt -w zeros3.go audit_history_prune_typed_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3662/owner-root.json zeros3.go audit_history_prune_typed_test.go);$GOMAXPROCS"
targets='^TestMA3772DefaultPressure$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log env MA3772_RACE=1 go test -short -race -v -run "$targets" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA3772 exact' "../raw/$p.log")" = 1;done
printf '0\n' >../run.exit
