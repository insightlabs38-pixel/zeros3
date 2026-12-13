#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2568/run.exit ]||exit 0
test "$(cat ma2566/run.exit)" = 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
test "$(git hash-object ma2566/src/zeros3.go)" = 144010f964eb53b87dbc8271a4b8e82f1c17f7aa
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2568/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_MAINT_WORKERS=2
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2568/src/;done
cp ma2566/src/{zeros3.go,ma2566_stock_test.go} ma2568/src/
cp ma2568/ma2568_test.go ma2568/src/
export MA2568_STORE="$(realpath -e -- "$(cat ma2498/tmp/fixture.path)")"
case "$MA2568_STORE" in "$PWD"/ma2498/tmp/store.*) ;; *) exit 2;; esac
test -d "$MA2568_STORE"
cd ma2568/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2566_stock_test.go ma2568_test.go);$GOMAXPROCS;$GOGC"
binary="$PWD/../tmp/zeros3.test"
if [ ! -x "$binary" ];then rm -f ../raw/build.log.build.sha256;fi
run_phase build ../raw/build.log go test -c -o "$binary"
key="$AUDIT_INPUT_KEY"
for cap in 3000MiB 192MiB;do for rep in 0 1 2 3;do for i in 0 1 2;do
 arm=$(((rep+i)%3))
 AUDIT_INPUT_KEY="$key;$cap;$arm"
 MA2568_MODE="$arm" GOMEMLIMIT="$cap" run_phase proof "../raw/$cap-rep$rep-arm$arm.log" "$binary" -test.v -test.run '^TestMA2568ProcessPeak$' -test.timeout=160s
done;done;done
grep -h 'MA2568 arm=' ../raw/*-rep*-arm*.log >../raw/paired.txt
test "$(wc -l <../raw/paired.txt)" = 24
test "$(sed -n 's/^.*report=//p' ../raw/paired.txt|sort -u|wc -l)" = 1
printf '0\n' >../run.exit
