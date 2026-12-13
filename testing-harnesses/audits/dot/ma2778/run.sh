#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..420};do
 if [[ -f ma2777/run.exit ]] || grep -q 'phase .* exited' ma2777/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2778/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2778/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2778/src/;done
test "$(cat ma2772/run.exit)" = 0
python3 ma2766/generate.py "$owner" ma2778/tmp/extent.go
python3 ma2778/generate.py ma2778/tmp/extent.go ma2778/src/zeros3.go
gofmt -w ma2778/{seal_compare_test.go,src/zeros3.go}
cp ma2766/verify_extent_test.go ma2763/tail_refresh_test.go ma2744/record_group_append_test.go ma2772/full_verify_history_test.go ma2761/small_pin_holdout_test.go ma2778/seal_compare_test.go ma2778/src/
python3 - ma2778/src/tail_refresh_test.go <<'PYTEST'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();a=s.index('func TestMA2763SharedReaderAppendTail');s=s[:a];s=s[:s.rindex('import (')]+'import "testing"\n\n'+s[s.index('func ma2763Frame'):];p.write_text(s)
PYTEST
gofmt -w ma2778/src/tail_refresh_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2778/src/{zeros3.go,verify_extent_test.go,tail_refresh_test.go,record_group_append_test.go,seal_compare_test.go,full_verify_history_test.go,small_pin_holdout_test.go,zeros3_b9_test.go});$GOMAXPROCS"
cd ma2778/src
run_phase build ../raw/build.log go test -c -o ../tmp/runner .
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/runner ../run.sh)"
export MA2766_RELEASE="$r/ma2755/tmp/fixture-release/store" MA2772_FIXTURE="$r/ma2772/tmp/fixture"
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../../ma2772/raw/frozen-group.sha256 ../../ma2755/raw/expected-inventories.sha256)"
run_phase compare-seal ../raw/compare-seal.log env MA2778_SEALS="$MA2772_FIXTURE" ../tmp/runner -test.v -test.run '^TestMA2778LiveSealComparison$' -test.timeout=80s
run_phase paired ../raw/paired.log bash -c '
 set -euo pipefail
 order=(0 1 3 2)
 arms=(stock reuse compare both)
 for shape in history release;do
  for k in {0..7};do
   for off in "${order[@]}";do
    i=$(((k+off)%4))
    if [[ "$shape" == history ]];then
     env MA2766_MODE="${arms[i]}" MA2772_PAIR="$k" ../tmp/runner -test.v -test.run "^TestMA2772WholeVerifyHistory$" -test.timeout=180s
    else
     env MA2766_SHAPE="$shape" MA2766_FIXTURE="$MA2766_RELEASE" MA2766_MODE="${arms[i]}" MA2766_PAIR="$k" ../tmp/runner -test.v -test.run "^TestMA2766VerifyGroupedExtents$" -test.timeout=160s
    fi
   done
  done
 done'
printf '0\n' >../run.exit
