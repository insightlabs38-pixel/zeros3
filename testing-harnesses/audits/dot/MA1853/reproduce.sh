#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma1853/run.exit ] || exit 0
test "$(cat ma1841/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df79-22ab85f"
cp ma1841/src/zeros3.go ma1853/src/
python3 ma1853/generate.py ma1853/src/zeros3.go
cp ma1853/ma1853_test.go ma1853/src/
python3 run-tools/extract-signed-fixture.py "$base" ma1853/src/audit_fixture_test.go
gofmt -w ma1853/src/{zeros3.go,ma1853_test.go,audit_fixture_test.go}
cd ma1853/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma1853_test.go audit_fixture_test.go);$GOMAXPROCS"
if [ ! -s ../tmp/analysis.test ];then rm -f ../raw/compile.log.compile.sha256;fi
run_phase compile ../raw/compile.log python3 ../../run-tools/time-command.py go test -c -o ../tmp/analysis.test zeros3.go ma1853_test.go audit_fixture_test.go
for round in 0 1;do
 for j in 0 1 2;do
  case "$(((j+round)%3))" in 0) layout=mixed;;1) layout=short;;2) layout=wide;;esac
  for step in 0 1;do
   arm=$(((step+round)%2))
   # Wide control uses only one 48–200 MB private fixture at a time.
   lane="$layout-$round-$arm"
   run_phase "probe-$lane" "../raw/probe-$lane.log" env MA1853_LAYOUT="$layout" LR596_CORPUS="$PWD/../../ma1775/tmp/ssa.tar" GOTMPDIR="$PWD/../tmp" ../tmp/analysis.test -test.short -test.v -test.run "^TestMA1853RawStageResidentMemory$/^authentic=true$/^pair=0$/^arm=$arm$" -test.timeout 90s
   test "$(grep -c 'MA1853 row' "../raw/probe-$lane.log")" = 1
  done
 done
done
cat ../raw/probe-*.log > ../raw/native.log
printf '0\n' >../run.exit
