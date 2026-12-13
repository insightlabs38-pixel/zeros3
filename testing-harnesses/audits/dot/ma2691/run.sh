#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2691/run.exit || exit 0
test "$(cat ma2685/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2691/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2685/src/{zeros3.go,wide_manifest_test.go,manifest_pass_test.go,stock_manifest_test.go});$GOMAXPROCS"
cd ma2685/src
out="$r/ma2691"
if [[ ! -x "$out/tmp/wide.test" ]]; then
 run_phase build "$out/raw/build.log" go test -c -o "$out/tmp/wide.test"
fi
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum "$out/tmp/wide.test")"
for idx in 0 1 2 3 4 5 6 7 8;do
 if (( idx % 2 ));then order=(one-pass stock);else order=(stock one-pass);fi
 for arm in "${order[@]}";do
   run_phase "p$idx-$arm" "$out/raw/p$idx-$arm.log" "$out/tmp/wide.test" -test.run '^$' -test.bench "^BenchmarkMA2685WideManifests$/^compact$/^$arm$" -test.benchmem -test.benchtime=250ms -test.count=1 -test.timeout=40s
 done
done
python3 "$out/summarize.py" "$out/raw" >"$out/raw/summary.json"
printf '0\n' >"$out/run.exit"
