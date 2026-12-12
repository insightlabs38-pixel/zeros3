#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma1848/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df79-22ab85f"
test "$(git hash-object "$base/zeros3.go")" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma1848/src/; done
cp "$base/zeros3.go" ma1848/src/
python3 ma1836/generate.py ma1848/src/zeros3.go
python3 ma1837/generate.py ma1848/src/zeros3.go
python3 ma1845/generate.py ma1848/src/zeros3.go
python3 - <<'TIMED'
from pathlib import Path
p=Path("ma1848/src/zeros3.go")
s=p.read_text(); a=s.index("func (cc *coldCarry) liveCovered(")
i=s.index(chr(10),a)
p.write_text(s[:i]+"""
 started:=time.Now()
 defer func(){ma1848CoverNanos.Add(time.Since(started).Nanoseconds());ma1848CoverCalls.Add(1)}()
"""+s[i:])
TIMED
cp ma1848/ma1848_test.go ma1848/src/
gofmt -w ma1848/src/{zeros3.go,ma1848_test.go}
cd ma1848/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma1848_test.go);$GOMAXPROCS"
if [ ! -s ../tmp/analysis.test ];then rm -f ../raw/compile.log.compile.sha256;fi
run_phase compile ../raw/compile.log python3 ../../run-tools/time-command.py go test -c -o ../tmp/analysis.test .
for lane in false true;do
 run_phase "probe-$lane" "../raw/probe-$lane.log" env LR596_CORPUS="$PWD/../../ma1775/tmp/ssa.tar" GOTMPDIR="$PWD/../tmp" ../tmp/analysis.test -test.short -test.v -test.run "^TestMA1848ColdContextCoverage$/^derived=$lane$" -test.timeout 160s
 test "$(grep -c 'MA1848 row' "../raw/probe-$lane.log")" = 12
done
cat ../raw/probe-*.log >../raw/native.log
printf '0\n' >../run.exit
