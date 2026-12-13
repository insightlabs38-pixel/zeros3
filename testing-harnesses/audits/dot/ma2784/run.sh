#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2784/run.exit || exit 0
test "$(cat ma2783/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2784/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=32768 ZEROS3_CHUNK_CACHE_MIB=0
export MA2777_ARCHIVES="$r/lr803/fixture"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2784/src/;done
python3 ma2783/generate.py "$owner" ma2784/tmp/lazy.go
python3 ma2784/generate.py ma2784/tmp/lazy.go ma2784/src/zeros3.go
python3 ma2784/primary_order.py ma2783/lazy_read_test.go ma2784/src/primary_order_test.go
cp ma2784/signed_pack_selection_test.go ma2777/archive_locator_test.go ma2784/src/
gofmt -w ma2784/src/{zeros3.go,signed_pack_selection_test.go,primary_order_test.go}
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2784/src/{zeros3.go,signed_pack_selection_test.go,primary_order_test.go,archive_locator_test.go,zeros3_b9_test.go});$GOMAXPROCS"
(cd ma2784/src;run_phase build ../raw/build.log go test -c -o ../tmp/runner .)
sha256sum ma2784/tmp/runner >ma2784/raw/runner.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2784/raw/runner.sha256 ma2777/raw/{input-archive-store.sha256,archive-input.sha256} ma2784/run.sh)"
run_phase primary-order ma2784/raw/primary-order.log env MA2784_MODE=both ma2784/tmp/runner -test.v -test.run '^TestMA2784PrimaryTierOrder$' -test.timeout=90s
f="$r/ma2784/tmp/signed-fixture"
if [[ ! -f "$f/.ma2784-ready" ]];then
 if [[ -d "$f" ]];then mv -- "$f" "$f.partial.$(date +%s)";fi
 rm -f ma2784/raw/seed.log.seed.sha256
 run_phase seed ma2784/raw/seed.log env MA2784_MODE=stock MA2784_SOURCE="$r/ma2777/tmp/archive-fixture" MA2784_BUILD="$f" ma2784/tmp/runner -test.v -test.run '^TestMA2784BuildSignedPackedFixture$' -test.timeout=240s
 grep -q 'objects=8 real_pieces=1024' ma2784/raw/seed.log
 touch "$f/.ma2784-ready"
fi
(cd "$f";find packs locator manifests bodies -type f \( -name '*.zlr' -o -name '*.pack' -o -name '*.zrg' -o -name '*.json' \) -print0|sort -z|xargs -0 -r sha256sum) >ma2784/raw/input-files.sha256
export MA2784_FIXTURE="$f"
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ma2784/raw/input-files.sha256)"
run_phase counts ma2784/raw/counts.log bash -c '
 set -euo pipefail
 for lane in default windowed;do
  w=0;if [[ "$lane" == windowed ]];then w=1;fi
  for a in stock lazy primary both;do
   env ZEROS3_PACK_WINDOWS="$w" MA2784_MODE="$a" MA2783_COUNT=1 MA2784_LANE="$lane" MA2784_PAIR=count ma2784/tmp/runner -test.v -test.run "^TestMA2784SignedPackedSelections$" -test.timeout=190s
  done
 done'
run_phase paired ma2784/raw/paired.log bash -c '
 set -euo pipefail
 order=(0 1 3 2); modes=(stock lazy primary both)
 for lane in default windowed;do
  w=0;if [[ "$lane" == windowed ]];then w=1;fi
  for k in {0..7};do
   for off in "${order[@]}";do
    a="${modes[$(((k+off)%4))]}"
    env ZEROS3_PACK_WINDOWS="$w" MA2784_MODE="$a" MA2784_LANE="$lane" MA2784_PAIR="$k" ma2784/tmp/runner -test.v -test.run "^TestMA2784SignedPackedSelections$" -test.timeout=190s
   done
  done
 done'
(cd "$f";sha256sum -c "$r/ma2784/raw/input-files.sha256") >ma2784/raw/unchanged.log
printf '0\n' >ma2784/run.exit
