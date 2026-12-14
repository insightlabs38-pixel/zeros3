#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3253/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3249/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2100000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3253/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
cd ma3249/src
base="$r/ma3253"; bin="$base/tmp/audit-mutex.test"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go);$GOMAXPROCS"
if [[ ! -x "$bin" ]];then rm -f "$base/raw/build.log.build.sha256"; fi
run_phase build "$base/raw/build.log" go test -c -o "$bin"
test -x "$bin"
pin="$(sha256sum "$bin")"
for round in 0 1;do
 for i in 0 1 2; do
  arm=$(( (i+round)%3 ))
  tag="r$round-arm$arm"
  m="$base/raw/$tag.mutex.pb.gz"
  b="$base/raw/$tag.block.pb.gz"
  if [[ ! -s "$m" || ! -s "$b" ]];then rm -f "$base/raw/$tag.log.$tag.sha256"; fi
  export AUDIT_INPUT_KEY="$pin;$round;$arm"
  run_phase "$tag" "$base/raw/$tag.log" "$bin" -test.v -test.count=1 -test.timeout=165s     -test.run="^TestMA3249SignedFirstPageWriters$/^15000000$/^32$/^[0-3]$/^$arm$"     -test.mutexprofile="$m" -test.mutexprofilefraction=1     -test.blockprofile="$b" -test.blockprofilerate=100000
  test "$(grep -c 'MA3249 gap_ms=' "$base/raw/$tag.log")" = 4
  go tool pprof -top -cum -nodecount=25 "$bin" "$m" >"$base/raw/$tag.mutex.txt"
  go tool pprof -top -cum -nodecount=25 "$bin" "$b" >"$base/raw/$tag.block.txt"
 done
done
printf '0\n' >"$base/run.exit"
