#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
[ ! -f ma2058/run.exit ] || exit 0
test "$(git hash-object ma2053/src/zeros3.go)" = ea18d054a80efd87d54ca1696aa1ecacad107056
test "$(grep -c 'MA2053 exact' ma2053/raw/focus.log)" = 144
cmp <(grep 'MA2053 exact' ma2053/raw/baseline.log) <(grep 'MA2053 exact' ma2053/raw/focus.log)
exec 9>native-stage-0329.lock; flock -w 1800 9
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2058/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df80-81-4074ce8"
test "$(git hash-object "$base/zeros3.go")" = 35aa81b3156f777d4d929b35fd3ea93998caff60
mkdir -p ma2058/tmp/stores
cp -an ma1958/tmp/store/{curl,nginx} ma2058/tmp/stores/
export MA2058_ROOT="$PWD/ma2058/tmp/stores"
for arm in stock candidate;do
 for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" "ma2058/$arm/";done
 src="$base/zeros3.go"; [[ $arm == stock ]] || src=ma2053/src/zeros3.go
 cp "$src" "ma2058/$arm/zeros3.go"
 cp ma2058/ma2058_test.go "ma2058/$arm/"
 (cd "ma2058/$arm";go test -c -o "$tmp/$arm" .)
done
for pair in 0 1 2;do
 if (( pair%2 ));then arms=(candidate stock);else arms=(stock candidate);fi
 for arm in "${arms[@]}";do
  MA2058_ROLE="$arm" "$tmp/$arm" -test.short -test.v -test.run '^TestMA2058PlannerGraph$' -test.count 1 -test.timeout 190s >"ma2058/raw/$arm-$pair.log" 2>&1
 done
done
canon(){ grep 'MA2058 row' "$1" | sed -E 's/role=(stock|candidate) //;s/ cpu=.*//';}
for f in ma2058/raw/{stock,candidate}-*.log;do
 test "$(grep -c 'MA2058 row' "$f")" = 6
 cmp <(canon "$f") <(canon ma2058/raw/stock-0.log)
done
printf '0\n' >ma2058/run.exit
