#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2498/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2498/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_MAINT_WORKERS=2
. ./run-tools/run_phase.sh
base="$PWD/recovery-df87-16a1be9"
if [ ! -s ma2478/tmp/exact-preview.go ];then bash ma2478/run.sh;fi
test "$(git hash-object ma2478/tmp/exact-preview.go)" = bd00a1b7e54c63f347d2d1427cdc979eb1b2876b
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2498/src/; done
rm -f ma2498/src/zeros3.go
cp ma2478/tmp/exact-preview.go ma2498/src/zeros3.go
cp ma2498/ma2498_test.go ma2498/src/
python3 ma2481/generate.py ma2498/src/zeros3.go
gofmt -w ma2498/src/{zeros3,ma2498_test}.go
cd ma2498/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df87_test.go ma2498_test.go);$GOMAXPROCS"
binary="$PWD/../tmp/zeros3.test"
if [ ! -x "$binary" ];then rm -f ../raw/build.log.build.sha256;fi
run_phase build ../raw/build.log go test -c -o "$binary"
marker=../tmp/fixture.path
if [ ! -s "$marker" ] || [ ! -d "$(cat "$marker" 2>/dev/null)" ];then
 export MA2498_STORE="$(mktemp -d "$PWD"/../tmp/store.XXXXXX)"
 basekey="$AUDIT_INPUT_KEY"; AUDIT_INPUT_KEY="$basekey;$MA2498_STORE"
 run_phase fixture ../raw/create.log "$binary" -test.v -test.run '^TestMA2498Build$' -test.timeout=230s
 printf '%s\n' "$MA2498_STORE" >"$marker"
 AUDIT_INPUT_KEY="$basekey"
fi
export MA2498_STORE="$(cat "$marker")"
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum "$marker" | cut -d ' ' -f1)"
for r in {0..3};do for i in {0..2};do
 arm=$(((r+i)%3))
 export MA2498_MODE="$arm"
 run_phase proof "../raw/rep$r-arm$arm.log" "$binary" -test.v -test.run '^TestMA2498Verify$' -test.timeout=145s
done;done
grep -h 'MA2498 proof\|MA2498 HWM' ../raw/rep*-arm*.log >../raw/paired.txt
test "$(wc -l <../raw/paired.txt)" = 12
test "$(sed -n 's/^.*report=//p' ../raw/paired.txt | sort -u | wc -l)" = 1
printf '0\n' >../run.exit
