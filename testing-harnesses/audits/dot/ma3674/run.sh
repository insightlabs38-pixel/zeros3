#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3662/upstream/zeros3.go)" = eef6ce19277b07e3c3f2ecfdd416d5a4ce0cad5d
test ! -f ma3674/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma3674/{src,tmp,raw}
python3 ma3674/hydrate.py >ma3674/raw/fixtures.log
zstd --version >>ma3674/raw/fixtures.log
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma3674/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$PWD"/ma3662/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3674/src/;done
python3 ma3674/generate.py ma3662/upstream/zeros3.go ma3674/src/zeros3.go
cp ma3674/ma3674_test.go ma3674/src/audit_history_prune_typed_test.go
cd ma3674/src
gofmt -w zeros3.go audit_history_prune_typed_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3662/owner-root.json ../raw/fixtures.log zeros3.go audit_history_prune_typed_test.go);$GOMAXPROCS"
targets='^TestMA3674(ZstdPricing|RankChain)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log env MA3674_RACE=1 go test -short -race -v -run "$targets" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA3674 exact' "../raw/$p.log")" = 3;done
printf '0\n' >../run.exit
