#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2804/run.exit || exit 0
test "$(cat ma2798/run.exit)" = 0
test "$(cat ma2801/run.exit)" = 0
test -x ma2801/tmp/runner
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2804/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768
export MA2777_ARCHIVES="$r/lr803/fixture" MA2784_FIXTURE="$r/ma2784/tmp/signed-fixture" MA2788_FIXTURE="$r/ma2788/tmp/wide-fixture" MA2793_RELEASE="$r/ma2755/tmp/fixture-release"
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
sha256sum -c ma2798/raw/runner.sha256
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2804/src/;done
python3 ma2804/generate.py "$owner" ma2804/src/zeros3.go
cp ma2798/tmp/{tiny,wide}_test.go ma2798/{concurrent,natural}_test.go ma2777/archive_locator_test.go ma2755/object_maintenance_test.go ma2804/src/
gofmt -w ma2804/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2804/src/{zeros3.go,tiny_test.go,wide_test.go,natural_test.go,concurrent_test.go})"
(cd ma2804/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2804/tmp/runner ma2801/tmp/runner ma2798/raw/runner.sha256 ma2784/raw/input-files.sha256 ma2788/raw/input-wide.sha256 ma2793/raw/input.sha256)"
run_phase paired ma2804/raw/paired.log bash -c '
 set -euo pipefail
 modes=(current global scoped off); order=(0 1 3 2)
 for n in 0 32;do
  for type in Tiny Wide Natural;do
   for p in {0..5};do
    for off in "${order[@]}";do
     a="${modes[$(((p+off)%4))]}";w=1
     case "$a" in
      scoped)bin=ma2804/tmp/runner;;
      global)bin=ma2801/tmp/runner;;
      off)bin=ma2798/tmp/owner-runner;w=0;;
      *)bin=ma2798/tmp/owner-runner;;
     esac
     env ZEROS3_PACK_WINDOWS="$w" ZEROS3_CHUNK_CACHE_MIB="$n" MA2798_MODE="$a" MA2798_PAIR="$p" "$bin" -test.v -test.run "^TestMA2798${type}$" -test.timeout=150s
    done
   done
  done
 done'
(cd "$MA2784_FIXTURE";sha256sum -c "$r/ma2784/raw/input-files.sha256") >ma2804/raw/check-tiny.log
(cd "$MA2788_FIXTURE";sha256sum -c "$r/ma2788/raw/input-wide.sha256") >ma2804/raw/check-wide.log
(cd "$MA2793_RELEASE";sha256sum -c "$r/ma2793/raw/input.sha256") >ma2804/raw/check-natural.log
printf '0\n' >ma2804/run.exit
