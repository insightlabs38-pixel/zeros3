#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..420};do
 if [[ -f ma2767/run.exit ]] || grep -q 'phase .* exited' ma2767/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2768/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2768/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2768/src/;done
python3 ma2768/generate.py "$owner" ma2768/src/zeros3.go
gofmt -w ma2768/{locator_boundary_test.go,src/zeros3.go}
cp ma2768/locator_boundary_test.go ma2768/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2768/src/{zeros3.go,locator_boundary_test.go,zeros3_df63_bench_test.go});$GOMAXPROCS;$ZEROS3_LOCATOR_RESIDENT"
cd ma2768/src
run_phase build ../raw/build.log go test -c -o ../tmp/runner .
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/runner ../run.sh)"
run_phase exact ../raw/exact.log ../tmp/runner -test.v -test.run '^TestMA2768BoundaryRepresentation$' -test.timeout=60s
for shape in modest large;do
 if [[ "$shape" == modest ]];then n=262144;p=64;else n=524288;p=128;fi
 f="$r/ma2768/tmp/fixture-$shape"
 if [[ ! -f "$f/.ma2768-ready" ]];then
  local_free="$(df -B1 --output=avail . | tail -1)"
  [[ "$local_free" -ge 700000000 ]] || { echo 'insufficient bounded fixture scratch'; exit 1; }
  if [[ -d "$f" ]];then mv -- "$f" "$f.partial.$(date +%s)";fi
  rm -f "../raw/seed-$shape.log.seed-$shape.sha256"
  mkdir -p "$f"
  run_phase "seed-$shape" "../raw/seed-$shape.log" env MA2768_LAYOUT=stock ZEROS3_DF63_STORE="$f" ZEROS3_DF63_BUILD="$p:4096:64" ../tmp/runner -test.v -test.run '^TestDF63Native$' -test.timeout=180s
  touch "$f/.ma2768-ready"
 fi
 (cd "$f";find locator packs -type f \( -name '*.zlr' -o -name '*.pack' \) -print0 | sort -z | xargs -0 -r sha256sum) >"../raw/input-$shape.sha256"
 grep -q '\.zlr$' "../raw/input-$shape.sha256"
done
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../raw/input-{modest,large}.sha256)"
run_phase paired ../raw/paired.log bash -c '
 set -euo pipefail
 for shape in modest large;do
  if [[ "$shape" == modest ]];then n=262144;else n=524288;fi
  for k in {0..5};do
   if ((k%2==0));then modes=(stock compact);else modes=(compact stock);fi
   for mode in "${modes[@]}";do
    env MA2768_RECORDS="$n" MA2768_FIXTURE="$PWD/../tmp/fixture-$shape" MA2768_SHAPE="$shape" MA2768_LAYOUT="$mode" MA2768_PAIR="$k" ../tmp/runner -test.v -test.run "^TestMA2768NativeLocatorProbes$" -test.timeout=160s
   done
  done
 done'
for shape in modest large;do
 f="$r/ma2768/tmp/fixture-$shape"
 (cd "$f"; sha256sum -c "$r/ma2768/raw/input-$shape.sha256") >"../raw/unchanged-$shape.log"
done
printf '0\n' >../run.exit
