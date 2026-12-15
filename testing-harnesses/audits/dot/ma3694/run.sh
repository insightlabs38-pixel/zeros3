#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3662/upstream/zeros3.go)" = eef6ce19277b07e3c3f2ecfdd416d5a4ce0cad5d
test ! -f ma3694/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
python3 lr934/hydrate.py >&2
mkdir -p ma3694/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma3694/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$PWD"/ma3662/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3694/src/;done
python3 ma3694/generate.py ma3662/upstream/zeros3.go ma3694/src/zeros3.go
cp ma3694/ma3694_test.go ma3694/src/audit_history_prune_typed_test.go
cd ma3694/src
gofmt -w zeros3.go audit_history_prune_typed_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3662/owner-root.json zeros3.go audit_history_prune_typed_test.go);$GOMAXPROCS"
targets='^TestMA3694(StoredWhole|WriteFailure)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log env MA3694_RACE=1 go test -short -race -v -run "$targets" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA3694 exact' "../raw/$p.log")" = 3;done
printf '0\n' >../run.exit
