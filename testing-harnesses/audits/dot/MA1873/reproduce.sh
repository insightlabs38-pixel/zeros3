#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma1873/run.exit ] || exit 0
test "$(cat ma1870/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df79-22ab85f"
cp "$base/zeros3.go" ma1873/base/
cp ma1870/src/zeros3.go ma1873/candidate/
for arm in base candidate;do
 cp ma1873/ma1873_test.go "ma1873/$arm/"
 python3 run-tools/extract-signed-fixture.py "$base" "ma1873/$arm/audit_fixture_test.go"
 gofmt -w "ma1873/$arm/ma1873_test.go" "ma1873/$arm/audit_fixture_test.go"
 (
 cd "ma1873/$arm"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma1873_test.go audit_fixture_test.go);$GOMAXPROCS"
 if [ ! -s "../tmp/$arm.test" ];then rm -f "../raw/$arm-compile.log.$arm-compile.sha256";fi
 run_phase "$arm-compile" "../raw/$arm-compile.log" go test -c -o "../tmp/$arm.test" zeros3.go ma1873_test.go audit_fixture_test.go
 )
done
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1873/{base,candidate}/zeros3.go ma1873/{base,candidate}/ma1873_test.go ma1775/tmp/ssa.tar);$GOMAXPROCS"
for round in 0 1 2;do
 for j in 0 1 2 3;do
  case "$(((j+round)%4))" in 0) lane=tiny;;1) lane=raw;;2) lane=deflate;;3) lane=small-compressed;;esac
  for step in 0 1;do
   if [ "$(((step+round)%2))" = 0 ];then arm=base;else arm=candidate;fi
   run_phase "probe-$lane-$round-$arm" "ma1873/raw/probe-$lane-$round-$arm.log" env LR596_CORPUS="$PWD/ma1775/tmp/ssa.tar" GOTMPDIR="$PWD/ma1873/tmp" MA1873_LAYOUT="$lane" "ma1873/tmp/$arm.test" -test.short -test.v -test.run '^TestMA1873CombinedVerifyAndScrub$' -test.timeout 120s
   test "$(grep -c 'MA1873 row' "ma1873/raw/probe-$lane-$round-$arm.log")" = 1
  done
 done
done
python3 - <<'PY'
from pathlib import Path
import re
dir=Path("ma1873/raw")
keys="verify_digest scrub_digest".split()
for f in sorted(dir.glob("probe-*-base.log")):
    g=Path(str(f).replace("-base.log","-candidate.log"))
    pick=lambda p:dict(x.split("=") for x in re.search(r"MA1873 row ([^\n]*)",p.read_text()).group(1).split())
    a,b=pick(f),pick(g)
    assert all(a[k]==b[k] for k in keys),(f,a,b)
PY
cat ma1873/raw/probe-*.log >ma1873/raw/native.log
printf '0\n' >ma1873/run.exit
