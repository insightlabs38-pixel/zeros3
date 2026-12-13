#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..450};do
 if [[ -f ma2776/run.exit ]] || grep -q 'phase .* exited' ma2776/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2850 9
test ! -f ma2777/run.exit || exit 0
test "$(cat ma2774/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2777/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768
export MA2777_ARCHIVES="$r/lr803/fixture"
sha256sum "$MA2777_ARCHIVES"/libarchive-3.8.{7,8,9}.tar.gz | sed "s|$r/||" >ma2777/raw/archive-input.sha256
cp "$owner" ma2777/owner/zeros3.go
python3 ma2777/generate.py ma2774/p24/zeros3.go ma2777/compact/zeros3.go
gofmt -w ma2777/compact/zeros3.go
for arm in owner compact;do
 for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" "ma2777/$arm/";done
 python3 ma2777/harness.py ma2768/locator_boundary_test.go "$arm" "ma2777/$arm/locator_boundary_test.go"
 cp ma2777/archive_locator_test.go "ma2777/$arm/"
 gofmt -w "ma2777/$arm/locator_boundary_test.go"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2777/$arm/{zeros3.go,locator_boundary_test.go,archive_locator_test.go,zeros3_df63_bench_test.go});$GOMAXPROCS;$ZEROS3_LOCATOR_RESIDENT"
 (cd "ma2777/$arm"; run_phase "$arm-build" "../raw/$arm-build.log" go test -c -o "../tmp/$arm-runner" .)
done
sha256sum ma2777/tmp/{owner,compact}-runner >ma2777/raw/runner.sha256
f="$r/ma2777/tmp/archive-fixture"
if [[ ! -f "$f/.ma2777-ready" ]];then
 if [[ -d "$f" ]];then mv -- "$f" "$f.partial.$(date +%s)";fi
 rm -f ma2777/raw/seed.log.seed.sha256
 mkdir -p "$f"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2777/raw/{runner.sha256,archive-input.sha256})"
 run_phase seed ma2777/raw/seed.log env MA2777_BUILD="$f" ma2777/tmp/owner-runner -test.v -test.run '^TestMA2777BuildArchivePacks$' -test.timeout=200s
 grep -q 'entries=131072' ma2777/raw/seed.log
 touch "$f/.ma2777-ready"
fi
(cd "$f";find packs locator -type f \( -name '*.zlr' -o -name '*.pack' \) -print0|sort -z|xargs -0 -r sha256sum) >ma2777/raw/input-archive-store.sha256
grep -q '\.zlr$' ma2777/raw/input-archive-store.sha256
for shape in modest large;do
 (cd "$r/ma2768/tmp/fixture-$shape";sha256sum -c "$r/ma2768/raw/input-$shape.sha256") >"ma2777/raw/before-$shape.log"
done
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2777/raw/{runner.sha256,input-archive-store.sha256,archive-input.sha256} ma2768/raw/input-{modest,large}.sha256 ma2777/run.sh);$GOMAXPROCS;$ZEROS3_LOCATOR_RESIDENT"
run_phase paired ma2777/raw/paired.log bash -c '
 set -euo pipefail
 order=(0 1 2); arms=(owner placebo compact)
 for shape in modest large archive;do
  src=""
  case "$shape" in
   modest) n=262144; store="$PWD/ma2768/tmp/fixture-modest";;
   large) n=524288; store="$PWD/ma2768/tmp/fixture-large";;
   archive) n=131072;store="$PWD/ma2777/tmp/archive-fixture";src="$MA2777_ARCHIVES";;
  esac
  for k in {0..11};do
   for off in "${order[@]}";do
    if ((k%2==0));then a="${arms[$(((k+off)%3))]}";else a="${arms[$(((k+3-off)%3))]}";fi
    binary="$a"; if [[ "$a" == placebo ]];then binary=owner;fi
    env MA2768_RECORDS="$n" MA2768_FIXTURE="$store" MA2768_SHAPE="$shape" MA2777_SAMPLE_ARCHIVES="$src" MA2777_LABEL="$a" MA2768_PAIR="$k" "ma2777/tmp/$binary-runner" -test.v -test.run "^TestMA2777NativeLocatorProbes$" -test.timeout=170s
   done
  done
 done'
for shape in modest large;do
 (cd "$r/ma2768/tmp/fixture-$shape";sha256sum -c "$r/ma2768/raw/input-$shape.sha256") >"ma2777/raw/after-$shape.log"
 cmp "ma2777/raw/before-$shape.log" "ma2777/raw/after-$shape.log"
done
(cd "$f";sha256sum -c "$r/ma2777/raw/input-archive-store.sha256") >ma2777/raw/after-archive.log
printf '0\n' >ma2777/run.exit
