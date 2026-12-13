#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2820/run.exit || exit 0
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2820/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2777_ARCHIVES="$r/lr803/fixture"
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944
sha256sum -c ma2777/raw/archive-input.sha256
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2820/src/;done
python3 ma2820/generate.py ma2667/stage/baseline.go ma2820/src/zeros3.go
cp ma2820/plan_test.go ma2808/publish_test.go ma2777/archive_locator_test.go ma2820/src/
gofmt -w ma2820/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2820/src/{zeros3.go,plan_test.go,publish_test.go,archive_locator_test.go})"
(cd ma2820/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2820/tmp/runner ma2777/raw/archive-input.sha256 ma2820/run.sh)"
core='TestMA2820Views|TestPack_(PlanBatchesBoundaries|CompactPreservesLogicalState|CompactIsDeterministicAndRepeatedHashesPackOnce)|TestTierRebalance_(DryRunThenApplyOnLooseChunks|MixedPacksAreRewritten)|TestDirectPackLife_(TierRebalanceBundlesAndLogicalHistoryUnchanged|RepackCompressesRawDirectPacksPreservingOrder)'
(cd ma2820/src;run_phase focused ../raw/focused.log env MA2820_MODE=views go test -short -v -run "^($core)$" -count=1 -timeout=180s)
run_phase paired ma2820/raw/paired.log bash -c '
set -euo pipefail
for kind in archive replicated-widths spare-cap;do
 for i in {0..5};do
  if ((i%2));then arms=(views stock);else arms=(stock views);fi
  for a in "${arms[@]}";do
   env MA2820_SHAPE="$kind" MA2820_PAIR="$i" MA2820_MODE="$a" ma2820/tmp/runner -test.v -test.run "^TestMA2820PlannerCosts$" -test.timeout=100s
  done
 done
done'
run_phase applied ma2820/raw/applied.log bash -c '
set -euo pipefail
for i in {0..5};do
 if ((i%2));then arms=(views stock);else arms=(stock views);fi
 for a in "${arms[@]}";do
  env MA2820_APPLY=1 MA2820_PAIR="$i" MA2820_MODE="$a" ma2820/tmp/runner -test.v -test.run "^TestMA2820Applied$" -test.timeout=100s
 done
done'
printf '0\n' >ma2820/run.exit
