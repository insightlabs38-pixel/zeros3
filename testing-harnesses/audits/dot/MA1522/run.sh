#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 2400 9
a="$(df -B1 . | awk 'NR==2{print $4}')";if [ "$a" -lt 1450000000 ];then python3 maintenance-0044/cache_trim.py "$d/cache";fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df7172/src"
test "$(git hash-object "$base/zeros3.go")" = 6eacd949501922ae8a80a1a84cfdabaf6434440a
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1522/tmp" MA1522_WORKSPACE="$PWD"
for mode in base edit;do cp "$base"/{go.mod,*.go} "ma1522/$mode/";cp ma1522/ma1522_test.go "ma1522/$mode/";gofmt -w "ma1522/$mode/ma1522_test.go";done
python3 ma1522/generate.py
. ./recovery-df67/audit/run-tools/run_phase.sh
for mode in base edit;do
 (
  cd "ma1522/$mode"
  export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma1522_test.go)"
  run_phase "build-$mode" "../raw/build-$mode.log" go test -c -o "../tmp/$mode.test"
  test -x "../tmp/$mode.test"
  run_phase "proof-$mode" "../raw/proof-$mode.log" "../tmp/$mode.test" -test.v -test.run '^TestMA1522ExactGateAndStoredBytes$' -test.timeout 180s
  test "$(grep -c 'MA1522 exact' "../raw/proof-$mode.log")" = 66
 )
done
cmp <(sed -n 's/^.*MA1522 exact //p' ma1522/raw/proof-base.log) <(sed -n 's/^.*MA1522 exact //p' ma1522/raw/proof-edit.log)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1522/{base,edit}/zeros3.go ma1522/ma1522_test.go ma1510/corpus/*.tar.xz)"
for pair in 0 1 2;do
 modes=(base edit);if ((pair%2));then modes=(edit base);fi
 for mode in "${modes[@]}";do
  run_phase "$pair-$mode" "ma1522/raw/$pair-$mode.log" "ma1522/tmp/$mode.test" -test.run '^$' -test.bench '^BenchmarkMA1522GateAndChosenCodec$' -test.benchtime 75ms -test.count 1 -test.timeout 120s
  test "$(grep -c '^BenchmarkMA1522GateAndChosenCodec/' "ma1522/raw/$pair-$mode.log")" = 12
 done
done
printf '0\n' >ma1522/run.exit
