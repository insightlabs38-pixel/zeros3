#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..200};do
 if [[ -f ma2755/run.exit ]] || tail -n1 ma2755/driver.log 2>/dev/null | grep -Eq 'phase .* exited';then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2761/run.exit || exit 0
test "$(cat ma2754/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go";guard="$r/ma2754/src/zeros3.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
test "$(git hash-object "$guard")" = "$(cat ma2754/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2761/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
gofmt -w ma2761/small_pin_holdout_test.go
for arm in owner guard;do
 f="$owner";if [[ "$arm" == guard ]];then f="$guard";fi
 for t in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$t" "ma2761/$arm/";done
 cp "$f" "ma2761/$arm/zeros3.go"
 cp ma2761/small_pin_holdout_test.go "ma2761/$arm/"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2761/$arm/{zeros3.go,small_pin_holdout_test.go,zeros3_test.go,zeros3_b9_test.go});$GOMAXPROCS"
 (cd "ma2761/$arm";run_phase "$arm-build" "../raw/$arm-build.log" go test -c -o "../tmp/$arm-runner" .)
done
sha256sum ma2761/tmp/{owner,guard}-runner >ma2761/raw/runner.sha256
f="$r/ma2761/tmp/fixture"
if [[ ! -f "$f/.ma2761-ready" ]];then
 if [[ -d "$f" ]];then mv -- "$f" "$f.partial.$(date +%s)";fi
 rm -f ma2761/raw/fixture.log.fixture.sha256
 mkdir -p "$f"
 export AUDIT_INPUT_KEY="$(sha256sum ma2761/tmp/owner-runner)"
 run_phase fixture ma2761/raw/fixture.log env MA2761_BUILD="$f" ma2761/tmp/owner-runner -test.v -test.run '^TestMA2761BuildPinFixture$' -test.timeout=200s
 grep -q 'MA2761 seed live=1536' ma2761/raw/fixture.log
 touch "$f/.ma2761-ready"
fi
(cd "$f";find bodies -type f -name \*.zrg -print0 | sort -z | xargs -0 -r sha256sum) >ma2761/raw/input-group-inventory.txt
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2761/raw/{runner.sha256,input-group-inventory.txt} ma2761/run.sh)"
run_phase paired ma2761/raw/paired.log bash -c '
 set -euo pipefail
 for shape in live retire;do
  for i in {0..5};do
   if ((i%2==0));then arms=(owner guard);else arms=(guard owner);fi
   for arm in "${arms[@]}";do
    env MA2761_FIXTURE="$PWD/ma2761/tmp/fixture" MA2761_ARM="$arm" MA2761_PAIR="$i" MA2761_SHAPE="$shape" ma2761/tmp/"$arm"-runner -test.v -test.run "^TestMA2761ActualPinMaintenance$" -test.timeout=160s
   done
  done
 done'
printf '0\n' >ma2761/run.exit
