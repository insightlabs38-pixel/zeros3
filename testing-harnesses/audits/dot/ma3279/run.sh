#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
mode="${1:---run}"
[[ "$mode" == --run || "$mode" == --materials ]]
if [[ "$mode" == --run && -f ma3279/run.exit ]]; then exit 0; fi
. ./run-tools/run_phase.sh
for stage in ma3259 ma3276; do test "$(cat "$stage/run.exit")" = 0; done
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1650000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3279/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go}; do ln -sfn "$f" ma3279/src/; done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go; do ln -sfn "$r/ma3121/upstream/$n" "ma3279/src/$n"; done
cp ma3279/ma3279_test.go ma3279/src/audit_applied_flat_test.go
cd ma3279/src
test ! -L zeros3.go
gofmt -w audit_applied_flat_test.go
for arm in stock flat; do
 if [[ "$arm" == stock ]]; then
   src="$r/ma3259/upstream/zeros3.go"; want=aa73397937384e88f2646b2417ef8ce3327ffb0d
 else
   src="$r/ma3276/src/zeros3.go"; want="$(cat "$r/ma3276/raw/engine.blob")"
 fi
 test "$(git hash-object "$src")" = "$want"
 cp "$src" zeros3.go
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_applied_flat_test.go);$GOMAXPROCS"
 out="../tmp/$arm.test"
 if [[ ! -x "$out" ]]; then rm -f "../raw/$arm-build.log.$arm-build.sha256"; fi
 run_phase "$arm-build" "../raw/$arm-build.log" go test -c -o "$out"
 test -x "$out"
done
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../tmp/{stock,flat}.test audit_applied_flat_test.go);$GOMAXPROCS"
export MA3279_ROOT="$r/ma3279/tmp/fixture"
if [[ ! -s "$MA3279_ROOT/cases.json" ]]; then
  # Keep an incomplete fixture at its own path; never overwrite data.
  if [[ -d "$MA3279_ROOT" ]]; then mv "$MA3279_ROOT" "$MA3279_ROOT.failed.$(date +%s)"; fi
  rm -f ../raw/fixture.log.fixture.sha256
fi
run_phase fixture ../raw/fixture.log ../tmp/stock.test -test.v -test.run '^TestMA3279CreateFixture$' -test.timeout=360s
test -s "$MA3279_ROOT/cases.json"
if [[ "$mode" == --materials ]]; then exit 0; fi
for round in 0 1 2 3 4; do
 case "$round" in 0|3) seq="0 1 2";;1|4) seq="1 2 0";;*) seq="2 0 1";; esac
 for arm in $seq; do
  bin=stock; [[ "$arm" != 1 ]] || bin=flat
  run_phase "round-$round-$arm" "../raw/round-$round-$arm.log" env MA3279_ROUND="$round" MA3279_ARM="$arm" "../tmp/$bin.test" -test.v -test.run '^TestMA3279AppliedProofPhase$' -test.timeout=120s
 done
done
python3 "$r/run-tools/compare-heldout-pairs.py" ../raw/round-*.log --tag 'MA3279 exact' --counts 30 --metrics 'alloc,mallocs,wall' --proof 'verified,fixture' --arms '1,2' >../raw/pairs.json
printf '0\n' >../run.exit
