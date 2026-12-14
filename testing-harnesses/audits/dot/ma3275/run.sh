#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3275/run.exit || exit 0
. ./run-tools/run_phase.sh
for stage in ma3259 ma3266; do test "$(cat "$stage/run.exit")" = 0; done
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2300000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3275/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=90 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go}; do ln -sfn "$f" ma3275/src/; done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go; do ln -sfn "$r/ma3121/upstream/$n" "ma3275/src/$n"; done
for n in zeros3_df97_test.go zeros3_df98_test.go; do
  test ! -L "ma3275/src/$n"
  cp "ma3259/upstream/$n" "ma3275/src/$n"
done
cp ma3275/ma3275_test.go ma3275/src/audit_signed_cohort_test.go
cd ma3275/src
test ! -L zeros3.go
for lane in stock grouped; do
  case "$lane" in
    stock) src="$r/ma3259/upstream/zeros3.go"; want=aa73397937384e88f2646b2417ef8ce3327ffb0d; grouped=false;;
    grouped) src="$r/ma3266/src/zeros3.go"; want=cd577c42b01d5efc852a140a5f90dc27e89dbb69; grouped=true;;
  esac
  test "$(git hash-object "$src")" = "$want"
  cp "$src" zeros3.go
  printf 'package main\nconst ma3275Grouped = %s\n' "$grouped" >audit_signed_cohort_mode_test.go
  gofmt -w audit_signed_cohort*_test.go
  export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_signed_cohort*_test.go);$GOMAXPROCS"
  run_phase "$lane-focus" "../raw/$lane-focus.log" go test -short -v -run '^TestMA3275SignedOffloadedRangeCohort$' -count=3 -timeout=120s
  run_phase "$lane-race" "../raw/$lane-race.log" go test -short -race -v -run '^TestMA3275SignedOffloadedRangeCohort$' -count=3 -timeout=150s
  for p in focus race; do
    test "$(grep -c 'MA3275 exact signed=17' "../raw/$lane-$p.log")" = 6
  done
done
printf '0\n' >../run.exit
