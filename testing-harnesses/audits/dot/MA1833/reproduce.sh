#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma1833/run.exit ] || exit 0
test "$(cat ma1828/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df79-22ab85f"
cp ma1828/src/zeros3.go ma1833/src/
python3 ma1833/generate.py ma1833/src/zeros3.go
cp ma1833/ma1833_test.go ma1833/src/
python3 run-tools/extract-signed-fixture.py "$base" ma1833/src/audit_fixture_test.go
gofmt -w ma1833/src/{zeros3.go,ma1833_test.go,audit_fixture_test.go}
cd ma1833/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma1833_test.go audit_fixture_test.go);$GOMAXPROCS"
if [ ! -s ../tmp/analysis.test ];then rm -f ../raw/compile.log.compile.sha256;fi
run_phase compile ../raw/compile.log python3 ../../run-tools/time-command.py go test -c -o ../tmp/analysis.test zeros3.go ma1833_test.go audit_fixture_test.go
for layout in multi single;do
for round in 0 1;do
 for j in 0 1 2 3;do
  pos=$(((j+round)%4)); arm=$((pos%2))
  if [ "$pos" -lt 2 ];then auth=false;else auth=true;fi
  run_phase "probe-$layout-$round-$pos" "../raw/probe-$layout-$round-$pos.log" env MA1833_LAYOUT="$layout" LR596_CORPUS="$PWD/../../ma1775/tmp/ssa.tar" GOTMPDIR="$PWD/../tmp" ../tmp/analysis.test -test.short -test.v -test.run "^TestMA1833RawStageResidentMemory$/^authentic=$auth$/^pair=0$/^arm=$arm$" -test.timeout 90s
  test "$(grep -c 'MA1833 row' "../raw/probe-$layout-$round-$pos.log")" = 1
 done
done
done
cat ../raw/probe-*.log > ../raw/native.log
printf '0\n' >../run.exit
