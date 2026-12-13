#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2785/run.exit || exit 0
test "$(cat ma2783/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2785/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768
export MA2777_ARCHIVES="$r/lr803/fixture"
cp "$owner" ma2785/owner/zeros3.go
python3 ma2785/generate.py ma2783/src/zeros3.go ma2785/lazy/zeros3.go
python3 ma2785/harness.py ma2783/lazy_read_test.go ma2777/archive_locator_test.go ma2785/tmp/native_probe_test.go
gofmt -w ma2785/lazy/zeros3.go ma2785/tmp/{native_probe_test,cold_corpus_test}.go
for arm in owner lazy;do
 for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" "ma2785/$arm/";done
 cp ma2785/tmp/{native_probe_test,cold_corpus_test}.go "ma2785/$arm/"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2785/$arm/{zeros3.go,native_probe_test.go,cold_corpus_test.go,zeros3_df63_bench_test.go});$GOMAXPROCS;$ZEROS3_LOCATOR_RESIDENT"
 (cd "ma2785/$arm";run_phase "$arm-build" "../raw/$arm-build.log" go test -c -o "../tmp/$arm-runner" .)
done
sha256sum ma2785/tmp/{owner,lazy}-runner >ma2785/raw/runner.sha256
f="$r/ma2785/tmp/cold-fixture"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2785/raw/runner.sha256 ma2777/raw/archive-input.sha256 ma2785/run.sh)"
if [[ ! -f "$f/.ma2785-ready" ]];then
 if [[ -d "$f" ]];then mv -- "$f" "$f.partial.$(date +%s)";fi
 rm -f ma2785/raw/seed.log.seed.sha256
 mkdir -p "$f"
 run_phase seed ma2785/raw/seed.log env MA2785_BUILD="$f" ma2785/tmp/owner-runner -test.v -test.run '^TestMA2785BuildColdPacks$' -test.timeout=200s
 grep -q 'entries=131072' ma2785/raw/seed.log
 touch "$f/.ma2785-ready"
fi
(cd "$f";find tiers/ locator/ -type f \( -name '*.zlr' -o -name '*.pack' \) -print0|sort -z|xargs -0 -r sha256sum) >ma2785/raw/input-cold.sha256
grep -q '\.zlr$' ma2785/raw/input-cold.sha256
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2785/raw/input-cold.sha256 ma2777/raw/input-archive-store.sha256 ma2768/raw/input-large.sha256)"
run_phase paired ma2785/raw/paired.log bash -c '
 set -euo pipefail
 for shape in large archive single cold;do
  src=""; resident=32768; single=0
  case "$shape" in
   large) n=524288; store="$PWD/ma2768/tmp/fixture-large";;
   archive) n=131072;store="$PWD/ma2777/tmp/archive-fixture";src="$MA2777_ARCHIVES";;
   single) n=131072;store="$PWD/ma2777/tmp/archive-fixture";src="$MA2777_ARCHIVES";resident=0;single=1;;
   cold) n=131072;store="$PWD/ma2785/tmp/cold-fixture";src="$MA2777_ARCHIVES";;
  esac
  for k in {0..5};do
   if ((k%2==0));then arms=(owner lazy);else arms=(lazy owner);fi
   for a in "${arms[@]}";do
    env ZEROS3_LOCATOR_RESIDENT="$resident" MA2785_SINGLE="$single" MA2783_MODE="$a" MA2783_SHAPE="$shape" MA2783_RECORDS="$n" MA2783_PAIR="$k" MA2783_FIXTURE="$store" MA2777_SAMPLE_ARCHIVES="$src" "ma2785/tmp/$a-runner" -test.v -test.run "^TestMA2785ReadPackBytes$" -test.timeout=220s
   done
  done
 done'
(cd "$f";sha256sum -c "$r/ma2785/raw/input-cold.sha256") >ma2785/raw/unchanged.log
python3 ma2785/summarize.py ma2785/raw/paired.log >ma2785/raw/summary.json
printf '0\n' >ma2785/run.exit
