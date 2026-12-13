#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2798/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2798/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" MA2784_FIXTURE="$r/ma2784/tmp/signed-fixture" MA2788_FIXTURE="$r/ma2788/tmp/wide-fixture" MA2793_RELEASE="$r/ma2755/tmp/fixture-release"
for f in "$MA2784_FIXTURE/.ma2784-ready" "$MA2788_FIXTURE/.ma2788-ready" "$MA2793_RELEASE/.ma2755-ready";do test -f "$f";done
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
cp "$owner" ma2798/owner/zeros3.go
python3 ma2798/generate.py "$owner" ma2798/tiny/zeros3.go
python3 ma2791/harness.py ma2784/signed_pack_selection_test.go ma2798/tmp/tiny-base.go ma2788/wide_test.go ma2798/tmp/wide-base.go
gofmt -w ma2798/tmp/{tiny-base,wide-base}.go
python3 ma2798/harness.py ma2798/tmp/tiny-base.go ma2798/tmp/tiny_test.go ma2798/tmp/wide-base.go ma2798/tmp/wide_test.go
gofmt -w ma2798/tiny/zeros3.go ma2798/tmp/{tiny,wide}_test.go
for a in owner tiny;do
 for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" "ma2798/$a/";done
 cp ma2798/tmp/{tiny,wide}_test.go ma2798/{natural,concurrent}_test.go ma2777/archive_locator_test.go ma2755/object_maintenance_test.go "ma2798/$a/"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum "ma2798/$a/"*.go)"
 (cd ma2798/"$a";run_phase "$a-build" "../raw/$a-build.log" go test -c -o "../tmp/$a-runner" .)
done
sha256sum ma2798/tmp/{owner,tiny}-runner >ma2798/raw/runner.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2798/raw/runner.sha256 ma2784/raw/input-files.sha256 ma2788/raw/input-wide.sha256 ma2793/raw/input.sha256)"
run_phase paired ma2798/raw/paired.log bash -c '
 set -euo pipefail
 modes=(owner placebo tiny)
 for n in 0 32;do
  for type in Tiny Wide Natural;do
   for p in {0..5};do
    for off in 0 1 2;do
     if ((p%2));then k=$(((p+3-off)%3));else k=$(((p+off)%3));fi
     a="${modes[k]}";bin="$a";if [[ "$a" == placebo ]];then bin=owner;fi
     env ZEROS3_CHUNK_CACHE_MIB="$n" MA2798_MODE="$a" MA2798_PAIR="$p" "ma2798/tmp/$bin-runner" -test.v -test.run "^TestMA2798${type}$" -test.timeout=140s
    done
   done
  done
 done'
(cd ma2798/tiny;run_phase race ../raw/race.log env ZEROS3_CHUNK_CACHE_MIB=32 MA2798_MODE=tiny MA2798_PAIR=race go test -race -short -v -run '^Test(MA2798Concurrent|B5RepeatedSpanAdmitsAuthority)$' -count=1 -timeout=270s)
grep -q 'lane=wide clients=8 requests=288' ma2798/raw/race.log
grep -q 'lane=tiny clients=8 requests=288' ma2798/raw/race.log
printf '0\n' >ma2798/run.exit
