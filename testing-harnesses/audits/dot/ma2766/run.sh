#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..420};do
 if [[ -f ma2765/run.exit ]] || grep -q 'phase .* exited' ma2765/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2766/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2766/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2766/src/;done
python3 ma2766/generate.py "$owner" ma2766/src/zeros3.go
gofmt -w ma2766/{verify_extent_test.go,src/zeros3.go}
cp ma2766/verify_extent_test.go ma2763/tail_refresh_test.go ma2744/record_group_append_test.go ma2766/src/
python3 - ma2766/src/tail_refresh_test.go <<'PYTEST'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();a=s.index('func TestMA2763SharedReaderAppendTail');s=s[:a];s=s[:s.rindex('import (')]+'import "testing"\n\n'+s[s.index('func ma2763Frame'):];p.write_text(s)
PYTEST
gofmt -w ma2766/src/tail_refresh_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2766/src/{zeros3.go,verify_extent_test.go,tail_refresh_test.go,record_group_append_test.go,zeros3_b9_test.go});$GOMAXPROCS"
cd ma2766/src
run_phase build ../raw/build.log go test -c -o ../tmp/runner .
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/runner ../run.sh)"
export MA2766_RELEASE="$r/ma2755/tmp/fixture-release/store" MA2766_SHORT="$r/ma2761/tmp/fixture"
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../../ma2761/raw/input-group-inventory.txt ../../ma2755/raw/expected-inventories.sha256)"
run_phase paired ../raw/paired.log bash -c '
 set -euo pipefail
 order=(0 1 2)
 arms=(stock direct reuse)
 for shape in release short default;do
  case "$shape" in
   release) f="$MA2766_RELEASE";;
   short) f="$MA2766_SHORT";;
   default) f="";;
  esac
  for k in {0..5};do
   for off in "${order[@]}";do
    if ((k%2==0));then i=$(((k+off)%3));else i=$(((k+3-off)%3));fi
    env MA2766_SHAPE="$shape" MA2766_FIXTURE="$f" MA2766_MODE="${arms[i]}" MA2766_PAIR="$k" ../tmp/runner -test.v -test.run "^TestMA2766VerifyGroupedExtents$" -test.timeout=140s
   done
  done
 done'
printf '0\n' >../run.exit
