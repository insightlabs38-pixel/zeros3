#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma1861/run.exit ] || exit 0
test "$(cat ma1851/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df79-22ab85f"
cp "$base/zeros3.go" ma1861/base/
cp ma1851/src/zeros3.go ma1861/candidate/
for arm in base candidate;do
 cp ma1861/ma1861_test.go "ma1861/$arm/"
 python3 run-tools/extract-signed-fixture.py "$base" "ma1861/$arm/audit_fixture_test.go"
 gofmt -w "ma1861/$arm/ma1861_test.go" "ma1861/$arm/audit_fixture_test.go"
 (
 cd "ma1861/$arm"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma1861_test.go audit_fixture_test.go);$GOMAXPROCS"
 if [ ! -s "../tmp/$arm.test" ];then rm -f "../raw/$arm-compile.log.$arm-compile.sha256";fi
 run_phase "$arm-compile" "../raw/$arm-compile.log" go test -c -o "../tmp/$arm.test" zeros3.go ma1861_test.go audit_fixture_test.go
 )
done
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1861/{base,candidate}/zeros3.go ma1861/{base,candidate}/ma1861_test.go ma1775/tmp/ssa.tar);$GOMAXPROCS"
for round in 0 1 2;do
 for j in 0 1 2 3;do
  case "$(((j+round)%4))" in 0) lane=mixed;;1) lane=wide;;2) lane=short;;3) lane=plain;;esac
  for step in 0 1;do
   if [ "$(((step+round)%2))" = 0 ];then arm=base;else arm=candidate;fi
   run_phase "probe-$lane-$round-$arm" "ma1861/raw/probe-$lane-$round-$arm.log" env LR596_CORPUS="$PWD/ma1775/tmp/ssa.tar" GOTMPDIR="$PWD/ma1861/tmp" MA1861_CASE="$lane" "ma1861/tmp/$arm.test" -test.short -test.v -test.run '^TestMA1861IntegratedCarry$' -test.timeout 120s
   test "$(grep -c 'MA1861 row' "ma1861/raw/probe-$lane-$round-$arm.log")" = 1
  done
 done
done
python3 - <<'PY'
from pathlib import Path
import re
dir=Path("ma1861/raw")
keys="written packs records plain digest".split()
for f in sorted(dir.glob("probe-*-base.log")):
    g=Path(str(f).replace("-base.log","-candidate.log"))
    pick=lambda p:dict(x.split("=") for x in re.search(r"MA1861 row ([^\n]*)",p.read_text()).group(1).split())
    a,b=pick(f),pick(g)
    assert all(a[k]==b[k] for k in keys),(f,a,b)
PY
cat ma1861/raw/probe-*.log >ma1861/raw/native.log
printf '0\n' >ma1861/run.exit
