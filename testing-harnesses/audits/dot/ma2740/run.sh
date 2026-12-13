#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2740/run.exit || exit 0
test "$(cat ma2738/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
owner="$r/ma2667/stage/baseline.go";hint="$r/ma2738/src/zeros3.go";base="$r/ma2729/src"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
test "$(git hash-object "$hint")" = "$(cat ma2738/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2740/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
gofmt -w ma2740/publish_physical_test.go
for arm in owner hint;do
  if [[ "$arm" == owner ]];then f="$owner";else f="$hint";fi
  for t in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$t" "ma2740/$arm/";done
  cp "$f" "ma2740/$arm/zeros3.go"
  cp ma2740/publish_physical_test.go "ma2740/$arm/"
  export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$f" ma2740/publish_physical_test.go);$GOMAXPROCS"
  (cd "ma2740/$arm";run_phase "$arm-build" "../raw/$arm-build.log" go test -c -o "../tmp/$arm-runner" .)
done
sha256sum ma2740/tmp/{owner,hint}-runner >ma2740/raw/runner.sha256
for n in 768 8192;do
 f="ma2740/tmp/base-$n"
 if [[ ! -f "$f/.ma2740-ready" ]];then
  if [[ -d "$f" ]];then mv -- "$f" "$f.partial.$(date +%s)";fi
  rm -f "ma2740/raw/base-$n.log.base-$n.sha256"
  mkdir -p "$f"
  export AUDIT_INPUT_KEY="$(sha256sum ma2740/tmp/owner-runner);$n"
  run_phase "base-$n" "ma2740/raw/base-$n.log" env MA2740_BUILD="$r/$f" MA2740_N="$n" ma2740/tmp/owner-runner -test.v -test.run '^TestMA2740Base$' -test.timeout=130s
  touch "$f/.ma2740-ready"
 fi
 (cd "$f"; find . -type f -name '*.pack' -print0 | sort -z | xargs -0 sha256sum) >"ma2740/raw/base-$n.files.sha256"
 test "$(wc -l <"ma2740/raw/base-$n.files.sha256")" = "$n"
done
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2740/raw/{runner.sha256,base-768.files.sha256,base-8192.files.sha256} ma2740/run.sh ma2740/publish_physical_test.go)"
run_phase paired ma2740/raw/paired.log bash -c '
 set -euo pipefail
 for n in 768 8192;do
  for p in {0..5};do
   if [[ "$n" == 768 ]];then
    if ((p%2==0));then labels=(owner-a hint);else labels=(hint owner-a);fi
   else
    case "$p" in
      0) labels=(owner-a owner-b hint);;
      1) labels=(owner-b hint owner-a);;
      2) labels=(hint owner-a owner-b);;
      3) labels=(hint owner-b owner-a);;
      4) labels=(owner-b owner-a hint);;
      5) labels=(owner-a hint owner-b);;
    esac
   fi
   for arm in "${labels[@]}";do
    runner=owner; [[ "$arm" != hint ]] || runner=hint
    env MA2740_FIXTURE="$PWD/ma2740/tmp/base-$n" MA2740_PAIR="$p" MA2740_ARM="$arm" MA2740_N="$n" "ma2740/tmp/$runner-runner" -test.v -test.run "^TestMA2740FullPublication$" -test.timeout=120s
   done
  done
 done
 '
printf '0\n' >ma2740/run.exit
