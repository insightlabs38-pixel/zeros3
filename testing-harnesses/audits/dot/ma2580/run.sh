#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2580/run.exit ]||exit 0
test "$(cat ma2576/run.exit)" = 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2576/src/zeros3.go)" = 61ebdb54b536da3810543862b51d4f5595095634
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2580/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_MAINT_WORKERS=2
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2580/src/;done
cp ma2576/src/zeros3.go ma2580/src/
python3 ma2580/build_test.py ma2576/src/ma2576_test.go ma2580/src/ma2580_test.go
gofmt -w ma2580/src/ma2580_test.go
export MA2576_TRAIN="$PWD/lr752/tmp/cmake-4.2.3.tar.gz" MA2576_TARGET="$PWD/lr735/fixture/cmake-4.3.6.tar.gz"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2580/src/{zeros3.go,ma2580_test.go} "$MA2576_TRAIN" "$MA2576_TARGET");$GOMAXPROCS;$GOGC"
cd ma2580/src
binary="$PWD/../tmp/zeros3.test"
if [ ! -x "$binary" ];then rm -f ../raw/build.log.build.sha256;fi
run_phase build ../raw/build.log go test -c -o "$binary"
key="$AUDIT_INPUT_KEY"
for cap in 3000MiB 128MiB;do for rep in 0 1 2;do for j in 0 1 2;do
 arm=$(((j+rep)%3))
 AUDIT_INPUT_KEY="$key;$cap;$arm"
 MA2580_ARM="$arm" GOMEMLIMIT="$cap" run_phase cover "../raw/$cap-rep$rep-arm$arm.log" "$binary" -test.v -test.run '^TestMA2580PresetWorkspaceProcess$' -test.timeout=140s
done;done;done
grep -h 'MA2580 arm=' ../raw/*-rep*-arm*.log >../raw/paired.txt
test "$(wc -l <../raw/paired.txt)" = 18
test "$(sed -n 's/^.*proof=//p' ../raw/paired.txt|sort -u|wc -l)" = 1
printf '0\n' >../run.exit
