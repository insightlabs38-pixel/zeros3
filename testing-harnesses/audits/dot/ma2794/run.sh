#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2794/run.exit || exit 0
test "$(cat ma2788/run.exit)" = 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2794/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=48 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" MA2788_FIXTURE="$r/ma2788/tmp/wide-fixture"
test -f "$MA2788_FIXTURE/.ma2788-ready"
sha256sum -c ma2788/raw/runner.sha256
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2794/src/;done
python3 ma2794/generate.py ma2788/primary/zeros3.go ma2794/src/zeros3.go
cp ma2788/wide_test.go ma2794/locator_value_test.go ma2794/src/
gofmt -w ma2794/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2794/src/{zeros3.go,wide_test.go,locator_value_test.go})"
(cd ma2794/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2794/tmp/runner ma2788/raw/runner.sha256 ma2788/raw/input-wide.sha256 ma2777/raw/archive-input.sha256)"
run_phase points ma2794/raw/points.log ma2794/tmp/runner -test.v -test.run '^TestMA2794ValueRows$' -test.timeout=60s
run_phase paired ma2794/raw/paired.log bash -c '
 set -euo pipefail
 modes=(owner placebo pointer value)
 order=(0 1 3 2)
 for n in 0 32;do
  for p in {0..7};do
   for off in "${order[@]}";do
    a="${modes[$(((p+off)%4))]}"
    case "$a" in
     value) bin=ma2794/tmp/runner;;
     pointer) bin=ma2788/tmp/primary-runner;;
     *) bin=ma2788/tmp/owner-runner;;
    esac
    env ZEROS3_CHUNK_CACHE_MIB="$n" MA2788_ARM="$a" MA2788_PAIR="$p" "$bin" -test.v -test.run "^TestMA2788WideSigned$" -test.timeout=95s
   done
  done
 done'
(cd "$MA2788_FIXTURE";sha256sum -c "$r/ma2788/raw/input-wide.sha256") >ma2794/raw/unchanged.log
printf '0\n' >ma2794/run.exit
