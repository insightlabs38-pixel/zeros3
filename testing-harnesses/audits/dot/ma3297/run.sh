#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3297/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3259/run.exit)" = 0
test "$(git hash-object ma3259/upstream/zeros3.go)" = aa73397937384e88f2646b2417ef8ce3327ffb0d
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1750000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3297/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3297/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3297/src/$n";done
test ! -L ma3297/src/zeros3.go
cp ma3259/upstream/zeros3_df97_test.go ma3259/upstream/zeros3_df98_test.go ma3297/src/
python3 ma3297/generate.py ma3259/upstream/zeros3.go ma3297/src/zeros3.go
cp ma3297/ma3297_test.go ma3297/src/audit_writer_mu_test.go
cd ma3297/src
gofmt -w zeros3.go audit_*test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA3297UnrelatedRemoteConfigLookups|DF23RemoteSpanBlocked|DF97WholeRemoteBatchesEqualIncumbent|DF98HedgeServesBuriedPage)$' -count=1 -timeout=300s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA3297UnrelatedRemoteConfigLookups|DF23RemoteSpanBlocked|DF97WholeRemoteBatchesEqualIncumbent|DF98HedgeServesBuriedPage)$' -count=1 -timeout=320s
test "$(grep -c 'MA3297 exact' ../raw/focus.log)" = 7
test "$(grep -c 'MA3297 exact' ../raw/race.log)" = 7

printf '0\n' >../run.exit
