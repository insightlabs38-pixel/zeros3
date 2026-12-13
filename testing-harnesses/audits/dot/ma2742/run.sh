#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..160}; do
 [[ ! -f ma2741/run.exit ]] || break
 if grep -Eq 'phase .* exited [1-9]' ma2741/driver.log;then exit 1;fi
 sleep 8
done
test "$(cat ma2741/run.exit)" = 0
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2742/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2742/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2742_FIXTURE="$r/ma2740/tmp/base-8192"
test -f "$MA2742_FIXTURE/.ma2740-ready"
(cd "$MA2742_FIXTURE";sha256sum -c "$r/ma2740/raw/base-8192.files.sha256" >/dev/null)
gofmt -w ma2742/publish_lock_test.go
for variant in synchronous prepared;do
 if [[ "$variant" = synchronous ]];then stage=ma2738;else stage=ma2741;fi
 f="$stage/src/zeros3.go"
 test "$(git hash-object "$f")" = "$(cat "$stage/raw/engine.blob")"
 for t in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$t" "ma2742/$variant/";done
 cp ma2742/publish_lock_test.go ma2740/publish_physical_test.go "ma2742/$variant/"
 python3 ma2742/instrument.py "$f" "ma2742/$variant/zeros3.go"
 gofmt -w "ma2742/$variant/zeros3.go"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2742/$variant/{zeros3.go,publish_lock_test.go,publish_physical_test.go});$GOMAXPROCS"
 (cd "ma2742/$variant";run_phase "$variant-build" "../raw/$variant-build.log" go test -c -o "../tmp/$variant-runner" .)
done
sha256sum ma2742/tmp/{synchronous,prepared}-runner >ma2742/raw/runner.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2742/raw/runner.sha256 ma2740/raw/base-8192.files.sha256 ma2742/run.sh);$GOMAXPROCS"
run_phase paired ma2742/raw/paired.log bash -c '
 set -euo pipefail
 for workers in 1 4;do
  for i in {0..5};do
   case "$i" in
     0) labels=(old-a old-b outside);;
     1) labels=(old-b outside old-a);;
     2) labels=(outside old-a old-b);;
     3) labels=(outside old-b old-a);;
     4) labels=(old-b old-a outside);;
     5) labels=(old-a outside old-b);;
   esac
   for arm in "${labels[@]}";do
    variant=synchronous;[[ "$arm" != outside ]] || variant=prepared
    env MA2742_WORKERS="$workers" MA2742_PAIR="$i" MA2742_ARM="$arm" "ma2742/tmp/$variant-runner"       -test.v -test.run "^TestMA2742TimedPackRegistryLock$" -test.timeout=100s
   done
  done
 done
 '
printf '0\n' >ma2742/run.exit
