#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2788/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2788/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=48 ZEROS3_PACK_WINDOWS=0
export MA2777_ARCHIVES="$r/lr803/fixture" MA2788_FIXTURE="$r/ma2788/tmp/wide-fixture"
owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
cp "$owner" ma2788/owner/zeros3.go
python3 ma2788/generate.py "$owner" ma2788/primary/zeros3.go
gofmt -w ma2788/primary/zeros3.go
for a in owner primary;do
 for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do ln -sf "$f" "ma2788/$a/";done
 cp ma2788/wide_test.go "ma2788/$a/"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2788/$a/{zeros3.go,wide_test.go});$(sha256sum ma2777/raw/archive-input.sha256)"
 (cd ma2788/"$a";run_phase "$a-build" "../raw/$a-build.log" go test -c -o "../tmp/$a-runner" .)
done
sha256sum ma2788/tmp/{owner,primary}-runner >ma2788/raw/runner.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2788/raw/runner.sha256 ma2788/run.sh ma2777/raw/archive-input.sha256)"
f="$MA2788_FIXTURE"
if [[ ! -f "$f/.ma2788-ready" ]];then
 if [[ -d "$f" ]];then mv -- "$f" "$f.partial.$(date +%s)";fi
 mkdir -p "$f"
 rm -f ma2788/raw/seed.log.seed.sha256
 run_phase seed ma2788/raw/seed.log env MA2788_SEED="$f" ma2788/tmp/owner-runner -test.v -test.run '^TestMA2788SeedWide$' -test.timeout=160s
 grep -q 'objects=36' ma2788/raw/seed.log
 touch "$f/.ma2788-ready"
fi
(cd "$f";find packs locator manifests bodies -type f -print0|sort -z|xargs -0 -r sha256sum) >ma2788/raw/input-wide.sha256
grep -q '\.zlr$' ma2788/raw/input-wide.sha256
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2788/raw/input-wide.sha256)"
run_phase paired ma2788/raw/paired.log bash -c '
 set -euo pipefail
 modes=(owner placebo primary)
 for n in 0 32;do
  for p in {0..5};do
   for off in 0 1 2;do
    a="${modes[$(((p+off)%3))]}";run="$a";if [[ "$a" == placebo ]];then run=owner;fi
    env ZEROS3_CHUNK_CACHE_MIB="$n" MA2788_ARM="$a" MA2788_PAIR="$p" "ma2788/tmp/$run-runner" -test.v -test.run "^TestMA2788WideSigned$" -test.timeout=100s
   done
  done
 done'
(cd "$f";sha256sum -c "$r/ma2788/raw/input-wide.sha256") >ma2788/raw/unchanged.log
printf '0\n' >ma2788/run.exit
