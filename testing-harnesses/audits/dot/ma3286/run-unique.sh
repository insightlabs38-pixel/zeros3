#!/bin/bash
# Complete just the added no-repeat control if the earlier 60-receipt
# process compiled before the fixture extension. Do not repeat it.
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
. ./run-tools/run_phase.sh
test "$(cat ma3284/run.exit)" = 0

focus_count="$(grep -c 'MA3286 paired round=' ma3286/raw/focus.log)"
race_count="$(grep -c 'MA3286 paired round=' ma3286/raw/race.log)"
if [[ "$focus_count" == 90 && "$race_count" == 90 ]]; then
  printf 'No supplemental test required; both full 90-receipt lanes present.\n' >ma3286/raw/unique.skip
  exit 0
fi
for n in "$focus_count" "$race_count"; do [[ "$n" == 60 || "$n" == 90 ]] || exit 1; done
mkdir -p ma3286/{unique-src,unique-tmp}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1650000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3286/unique-tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3286/unique-src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3286/unique-src/$n";done
test ! -L ma3286/unique-src/zeros3.go
python3 ma3282/generate.py ma3266/src/zeros3.go ma3286/unique-src/zeros3.go
python3 ma3282/build-test.py ma3275/ma3275_test.go ma3286/unique-src/audit_deferred_promotion_test.go
python3 ma3286/build-source.py ma3284/ma3284_test.go ma3286/unique-src/audit_natural_replay_test.go
cp ma3286/ma3286_test.go ma3286/unique-src/audit_counterbalanced_read_test.go
cp ma3266/src/{zeros3_df98_test.go,audit_hedge_clean_test.go} ma3286/unique-src/
cd ma3286/unique-src
gofmt -w zeros3.go audit_*test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go);$GOMAXPROCS"
target='^TestMA3286CounterbalancedReplays$/^unique-spread$'
if [[ "$focus_count" == 60 ]]; then
 run_phase unique-focus ../raw/unique-focus.log go test -short -v -run "$target" -count=1 -timeout=180s
 test "$(grep -c 'MA3286 paired round=' ../raw/unique-focus.log)" = 30
fi
if [[ "$race_count" == 60 ]]; then
 run_phase unique-race ../raw/unique-race.log go test -race -short -v -run "$target" -count=1 -timeout=210s
 test "$(grep -c 'MA3286 paired round=' ../raw/unique-race.log)" = 30
fi
printf '0\n' >../unique.exit
