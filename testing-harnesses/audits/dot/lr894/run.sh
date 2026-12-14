#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f lr894/run.exit || exit 0
. ./run-tools/run_phase.sh
for stage in ma3259 ma3274; do test "$(cat "$stage/run.exit")" = 0; done
test "$(git hash-object ma3259/upstream/zeros3.go)" = aa73397937384e88f2646b2417ef8ce3327ffb0d
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1700000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr894/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go}; do ln -sfn "$f" lr894/src/; done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go; do ln -sfn "$r/ma3121/upstream/$n" "lr894/src/$n"; done
test ! -L lr894/src/zeros3.go
python3 ma3264/generate.py ma3259/upstream/zeros3.go lr894/src/zeros3.go
cp lr894/lr894_test.go lr894/src/audit_proof_stripes_test.go
cd lr894/src
gofmt -w zeros3.go audit_proof_stripes_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_proof_stripes_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestLR894PieceStripedCompleteProof$' -count=1 -timeout=180s
run_phase race ../raw/race.log go test -short -race -v -run '^TestLR894PieceStripedCompleteProof$' -count=1 -timeout=210s
for p in focus race; do test "$(grep -c 'LR894 exact shape=' "../raw/$p.log")" = 60; done
printf '0\n' >../run.exit
