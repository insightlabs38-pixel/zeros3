#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(cat ma3712/run.exit)" = 0
test "$(cat ma3714/run.exit)" = 0
test ! -f ma3746/run.exit || exit 0
python3 lr934/hydrate.py >&2
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2350000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma3746/{stock,candidate,tmp,raw}
btmp=$(mktemp -d /tmp/zeros3-build.XXXXXX);trap 'rm -rf -- "$btmp"' EXIT
export TMPDIR="$r/ma3746/tmp" GOTMPDIR="$btmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
base=ma3662/upstream/zeros3.go
test "$(git hash-object "$base")" = eef6ce19277b07e3c3f2ecfdd416d5a4ce0cad5d
cp "$base" ma3746/stock/zeros3.go
cp "$base" ma3746/candidate/zeros3.go
patch --batch --fuzz=0 --quiet ma3746/candidate/zeros3.go <ma3712/sealed-df106-107-qualified-reconstruction-composition.patch
test "$(git hash-object ma3746/candidate/zeros3.go)" = "$(cat ma3712/raw/engine.blob)"
for build in stock candidate;do
 for f in "$r"/ma3662/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" "ma3746/$build/";done
 cp ma3746/ma3746_test.go "ma3746/$build/audit_reconstruction_composition_test.go"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma3662/owner-root.json "ma3746/$build/zeros3.go" ma3746/ma3746_test.go lr934/fixtures.json);runtime=$GOMAXPROCS"
 (cd "ma3746/$build";run_executable_phase "$build" "../raw/$build.log" "../tmp/$build" env GOMAXPROCS=4 go test -c -o "../tmp/$build")
done
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma3746/tmp/{stock,candidate} lr934/fixtures.json);$GOMAXPROCS"
for round in 0 1 2; do
 order=("$round" "$(((round+1)%3))" "$(((round+2)%3))")
 for mode in "${order[@]}";do
  target=stock;if [[ "$mode" == 1 ]];then target=candidate;fi
  (cd "ma3746/$target";export MA3746_ROUND="$round";run_phase "r$round-m$mode" "../raw/r$round-m$mode.log" "../tmp/$target" -test.short -test.v -test.run '^TestMA3746Signed$' -test.count=1 -test.timeout=320s)
 done
done
python3 ma3746/check.py >ma3746/raw/summary.json
printf '0\n' >ma3746/run.exit
