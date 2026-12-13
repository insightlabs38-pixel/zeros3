#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2797/run.exit || exit 0
test "$(cat ma2788/run.exit)" = 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2797/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=48 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" MA2788_FIXTURE="$r/ma2788/tmp/wide-fixture"
test -f "$MA2788_FIXTURE/.ma2788-ready"
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2797/src/;done
python3 ma2797/generate.py "$owner" ma2797/src/zeros3.go
cp ma2788/wide_test.go ma2797/long_test.go ma2797/src/
gofmt -w ma2797/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2797/src/{zeros3.go,wide_test.go,long_test.go})"
(cd ma2797/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2797/tmp/runner ma2788/raw/input-wide.sha256 ma2777/raw/archive-input.sha256)"
run_phase geometry ma2797/raw/geometry.log env MA2797_LAYOUT=uniform ma2797/tmp/runner -test.v -test.run '^TestMA2797Geometry$' -test.timeout=100s
f="$r/ma2797/tmp/long-fixture"
if [[ ! -f "$f/.ma2797-ready" ]];then
 if [[ -d "$f" ]];then mv -- "$f" "$f.partial.$(date +%s)";fi
 rm -f ma2797/raw/seed.log.seed.sha256
 run_phase seed ma2797/raw/seed.log env MA2797_SEED="$f" ma2797/tmp/runner -test.v -test.run '^TestMA2797Seed$' -test.timeout=120s
 grep -q 'long roots=2 parts=128 valid' ma2797/raw/seed.log
 touch "$f/.ma2797-ready"
fi
(cd "$f";find packs locator manifests bodies -type f -print0|sort -z|xargs -0 -r sha256sum)>ma2797/raw/input.sha256
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2797/raw/input.sha256)"
run_phase paired ma2797/raw/paired.log bash -c '
 set -euo pipefail
 for n in 0 32;do
  for shape in short long;do
   dir="$MA2788_FIXTURE"
   if [[ "$shape" == long ]];then dir="$PWD/ma2797/tmp/long-fixture";fi
   for p in {0..5};do
    if ((p%2));then order=(uniform stock);else order=(stock uniform);fi
    for a in "${order[@]}";do
     env ZEROS3_CHUNK_CACHE_MIB="$n" MA2797_LAYOUT="$a" MA2797_SHAPE="$shape" MA2797_PAIR="$p-cache$n" MA2797_FIXTURE="$dir" ma2797/tmp/runner -test.v -test.run "^TestMA2797Signed$" -test.timeout=200s
    done
   done
  done
 done'
(cd "$f";sha256sum -c "$r/ma2797/raw/input.sha256") >ma2797/raw/unchanged.log
printf '0\n' >ma2797/run.exit
