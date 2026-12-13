#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..420};do
 if [[ -f ma2775/run.exit ]] || grep -q 'phase .* exited' ma2775/driver.log 2>/dev/null;then break;fi
 sleep 8
done
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2776/run.exit || exit 0
test "$(cat ma2775/run.exit)" = 0
test "$(cat ma2773/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2776/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
cp "$owner" ma2776/owner/zeros3.go
python3 ma2775/generate.py "$owner" ma2776/extent/zeros3.go
gofmt -w ma2776/extent/zeros3.go
python3 ma2776/combine.py ma2776/extent/zeros3.go ma2773/src/zeros3.go ma2776/both/zeros3.go
gofmt -w ma2776/both/zeros3.go
python3 ma2776/signed_harness.py ma2765/signed_shared_test.go ma2776/tmp/signed_probe_test.go
python3 - <<'PYTEST'
from pathlib import Path
p=Path('ma2763/tail_refresh_test.go')
s=p.read_text();a=s.index('func TestMA2763SharedReaderAppendTail');s=s[:a]
s=s[:s.rindex('import (')]+'import "testing"\n\n'+s[s.index('func ma2763Frame'):]
Path('ma2776/tmp/group_helper_test.go').write_text(s)
PYTEST
gofmt -w ma2776/tmp/{group_helper_test.go,signed_probe_test.go}
for arm in owner extent both;do
 for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" "ma2776/$arm/";done
 cp ma2776/tmp/{group_helper_test.go,signed_probe_test.go} ma2766/verify_extent_test.go ma2772/full_verify_history_test.go ma2761/small_pin_holdout_test.go ma2744/record_group_append_test.go "ma2776/$arm/"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2776/"$arm"/*.go);$GOMAXPROCS"
 (cd "ma2776/$arm"; run_phase "$arm-build" "../raw/$arm-build.log" go test -c -o "../tmp/$arm-runner" .)
done
sha256sum ma2776/tmp/{owner,extent,both}-runner >ma2776/raw/runner.sha256
export MA2772_FIXTURE="$r/ma2772/tmp/fixture" MA2765_FIXTURE="$r/ma2761/tmp/fixture" MA2766_RELEASE="$r/ma2755/tmp/fixture-release/store"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2776/raw/runner.sha256 ma2772/raw/frozen-group.sha256 ma2761/raw/input-group-inventory.txt ma2755/raw/expected-inventories.sha256 ma2776/run.sh)"
run_phase paired ma2776/raw/paired.log bash -c '
 set -euo pipefail
 order=(0 1 2); arms=(owner extent both)
 for shape in history release signed;do
  for k in {0..7};do
   for off in "${order[@]}";do
    if ((k%2==0));then i=$(((k+off)%3));else i=$(((k+3-off)%3));fi
    a="${arms[i]}"; binary="ma2776/tmp/$a-runner"
    case "$shape" in
     history) env MA2766_MODE="$a" MA2772_PAIR="$k" "$binary" -test.v -test.run "^TestMA2772WholeVerifyHistory$" -test.timeout=170s;;
     release) env MA2766_SHAPE=release MA2766_FIXTURE="$MA2766_RELEASE" MA2766_MODE="$a" MA2766_PAIR="$k" "$binary" -test.v -test.run "^TestMA2766VerifyGroupedExtents$" -test.timeout=170s;;
     signed) env MA2766_MODE="$a" MA2776_PAIR="$k" "$binary" -test.v -test.run "^TestMA2776SignedSharedProbe$" -test.timeout=170s;;
    esac
   done
  done
 done'
printf '0\n' >ma2776/run.exit
