#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
# Native warm/dense range evidence raised this guard ahead of the lower
# priority corpus holdout. The outer launcher is still the only runner.
if [[ -f ma3814/run.exit && ! -f ma3844/run.exit ]]; then
    bash ma3844/run.sh || printf '%s\n' 'MA3844 incomplete; continue the independent corpus holdout.' >&2
fi
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3782/upstream/zeros3.go)" = e2c932bf3eee8a0f2dc6aff50bfde26d0fc24d47
test "$(cat ma3782/run.exit)" = 0
test ! -f ma3820/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma3820/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma3820/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
export MA3818_ASSETS="$PWD/ma3820/tmp" MA3818_OFS="$PWD/ma3820/tmp/ofs.pack"
for f in "$PWD"/ma3782/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3820/src/;done
bash ma3820/zlib-fixture.sh >&2
python3 ma3820/pack-geometry.py |tee ma3820/tmp/pack-check.txt >&2
python3 ma3818/generate.py ma3782/upstream/zeros3.go ma3820/src/zeros3.go
cp ma3818/ma3818_test.go ma3820/src/audit_history_prune_typed_test.go
cd ma3820/src
gofmt -w zeros3.go audit_history_prune_typed_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3782/owner-root.json zeros3.go audit_history_prune_typed_test.go "$MA3818_ASSETS/receipt.sha256" ../tmp/ofs.sha256);$GOMAXPROCS"
targets='^TestMA3818GitRootStream$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log env MA3818_RACE=1 go test -short -race -v -run "$targets" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA3818 exact' "../raw/$p.log")" = 3;done
printf '0\n' >../run.exit
