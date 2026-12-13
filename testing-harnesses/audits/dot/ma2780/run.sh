#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..420};do
 if [[ -f ma2778/run.exit ]] || grep -q 'phase .* exited' ma2778/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2780/run.exit || exit 0
test "$(cat ma2777/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2780/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768
export MA2777_ARCHIVES="$r/lr803/fixture"
sha256sum -c ma2777/raw/runner.sha256 >ma2780/raw/prior-check.log
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2780/src/;done
python3 ma2780/generate.py ma2777/compact/zeros3.go ma2780/src/zeros3.go
cp ma2777/compact/locator_boundary_test.go ma2777/archive_locator_test.go ma2780/src/
gofmt -w ma2780/src/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2780/src/{zeros3.go,locator_boundary_test.go,archive_locator_test.go,zeros3_df63_bench_test.go});$GOMAXPROCS;$ZEROS3_LOCATOR_RESIDENT"
(cd ma2780/src; run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
sha256sum ma2780/tmp/runner >ma2780/raw/runner.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2780/raw/{runner.sha256,prior-check.log} ma2777/raw/input-archive-store.sha256 ma2768/raw/input-large.sha256 ma2780/run.sh);$GOMAXPROCS"
run_phase paired ma2780/raw/paired.log bash -c '
 set -euo pipefail
 order=(0 1 5 2 4 3); arms=(owner placebo prior original hoisted fused)
 for shape in large archive;do
  src=""
  case "$shape" in
   large) n=524288; store="$PWD/ma2768/tmp/fixture-large";;
   archive) n=131072;store="$PWD/ma2777/tmp/archive-fixture";src="$MA2777_ARCHIVES";;
  esac
  for k in {0..11};do
   for off in "${order[@]}";do
    a="${arms[$(((k+off)%6))]}"
    b=ma2780/tmp/runner
    case "$a" in
     owner|placebo) b=ma2777/tmp/owner-runner;;
     prior) b=ma2777/tmp/compact-runner;;
    esac
    env MA2768_RECORDS="$n" MA2768_FIXTURE="$store" MA2768_SHAPE="$shape" MA2777_SAMPLE_ARCHIVES="$src" MA2777_LABEL="$a" MA2768_PAIR="$k" MA2780_BATCH="$a" "$b" -test.v -test.run "^TestMA2777NativeLocatorProbes$" -test.timeout=170s
   done
  done
 done'
(cd ma2768/tmp/fixture-large;sha256sum -c "$r/ma2768/raw/input-large.sha256") >ma2780/raw/unchanged-large.log
(cd ma2777/tmp/archive-fixture;sha256sum -c "$r/ma2777/raw/input-archive-store.sha256") >ma2780/raw/unchanged-archive.log
printf '0\n' >ma2780/run.exit
