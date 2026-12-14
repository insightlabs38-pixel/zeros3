#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3286/run.exit || exit 0
. ./run-tools/run_phase.sh
for stage in ma3259 ma3266 ma3275 ma3282 ma3284; do test "$(cat "$stage/run.exit")" = 0; done
test "$(git hash-object ma3266/src/zeros3.go)" = cd577c42b01d5efc852a140a5f90dc27e89dbb69
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1750000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3286/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3286/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3286/src/$n";done
test ! -L ma3286/src/zeros3.go
python3 ma3282/generate.py ma3266/src/zeros3.go ma3286/src/zeros3.go
python3 ma3282/build-test.py ma3275/ma3275_test.go ma3286/src/audit_deferred_promotion_test.go
cp ma3266/src/{zeros3_df98_test.go,audit_hedge_clean_test.go} ma3286/src/
python3 ma3286/build-source.py ma3284/ma3284_test.go ma3286/src/audit_natural_replay_test.go
cp ma3286/ma3286_test.go ma3286/src/audit_counterbalanced_read_test.go
cd ma3286/src
gofmt -w zeros3.go audit_*test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA3286CounterbalancedReplays$' -count=1 -timeout=320s
run_phase race ../raw/race.log go test -short -race -v -run '^TestMA3286CounterbalancedReplays$' -count=1 -timeout=380s
for p in focus race;do test "$(grep -c 'MA3284 exact scenario=' "../raw/$p.log")" = 90; test "$(grep -c 'MA3286 paired round=' "../raw/$p.log")" = 90;done
printf '0\n' >../run.exit
