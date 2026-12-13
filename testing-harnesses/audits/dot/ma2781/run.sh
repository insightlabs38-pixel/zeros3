#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..420};do
 if [[ -f ma2780/run.exit ]] || grep -q 'phase .* exited' ma2780/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2781/run.exit || exit 0
test "$(cat ma2778/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2781/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2772_FIXTURE="$r/ma2772/tmp/fixture" MA2765_FIXTURE="$r/ma2761/tmp/fixture" MA2766_RELEASE="$r/ma2755/tmp/fixture-release/store"
sha256sum -c ma2776/raw/runner.sha256 >ma2781/raw/prior-check.log
python3 ma2781/generate.py "$owner" ma2778/src/zeros3.go ma2781/compare/zeros3.go
python3 ma2781/generate.py ma2775/src/zeros3.go ma2778/src/zeros3.go ma2781/both/zeros3.go
gofmt -w ma2781/{compare,both}/zeros3.go
for arm in compare both;do
 for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" "ma2781/$arm/";done
 cp ma2776/owner/{group_helper_test.go,signed_probe_test.go,verify_extent_test.go,full_verify_history_test.go,small_pin_holdout_test.go,record_group_append_test.go} ma2778/seal_compare_test.go "ma2781/$arm/"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2781/"$arm"/*.go);$GOMAXPROCS"
 (cd "ma2781/$arm"; run_phase "$arm-build" "../raw/$arm-build.log" go test -c -o "../tmp/$arm-runner" .)
 run_phase "seals-$arm" "ma2781/raw/seals-$arm.log" env MA2778_SEALS="$MA2772_FIXTURE" "ma2781/tmp/$arm-runner" -test.v -test.run '^TestMA2778LiveSealComparison$' -test.timeout=100s
done
sha256sum ma2781/tmp/{compare,both}-runner >ma2781/raw/runner.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2781/raw/{runner.sha256,prior-check.log} ma2772/raw/frozen-group.sha256 ma2761/raw/input-group-inventory.txt ma2755/raw/expected-inventories.sha256 ma2781/run.sh)"
run_phase paired ma2781/raw/paired.log bash -c '
 set -euo pipefail
 order=(0 1 4 2 3); arms=(owner placebo extent compare both)
 for shape in history release signed;do
  for k in {0..9};do
   for off in "${order[@]}";do
    a="${arms[$(((k+off)%5))]}"
    case "$a" in
     owner|placebo) b=ma2776/tmp/owner-runner;;
     extent) b=ma2776/tmp/extent-runner;;
     *) b="ma2781/tmp/$a-runner";;
    esac
    case "$shape" in
     history) env MA2766_MODE="$a" MA2772_PAIR="$k" "$b" -test.v -test.run "^TestMA2772WholeVerifyHistory$" -test.timeout=170s;;
     release) env MA2766_SHAPE=release MA2766_FIXTURE="$MA2766_RELEASE" MA2766_MODE="$a" MA2766_PAIR="$k" "$b" -test.v -test.run "^TestMA2766VerifyGroupedExtents$" -test.timeout=170s;;
     signed) env MA2766_MODE="$a" MA2776_PAIR="$k" "$b" -test.v -test.run "^TestMA2776SignedSharedProbe$" -test.timeout=170s;;
    esac
   done
  done
 done'
printf '0\n' >ma2781/run.exit
