#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2616/run.exit ]||exit 0
test "$(cat ma2611/run.exit)" = 0
base="$PWD/ma2508/tmp/base"
o="$PWD/ma2605/tmp/clean.go"
test "$(git hash-object "$o")" = "$(cat ma2605/raw/engine.blob)"
test "$(git hash-object ma2611/src/zeros3.go)" = "$(cat ma2611/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2616/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_MAINT_WORKERS=8
. ./run-tools/run_phase.sh
for s in control src; do
 for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" "ma2616/$s/";done
 cp ma2616/ma2616_test.go ma2601/original/zeros3_df88_test.go "ma2616/$s/"
done
cp "$o" ma2616/control/zeros3.go
cp ma2611/src/zeros3.go ma2616/src/
gofmt -w ma2616/src/zeros3.go
git hash-object ma2616/src/zeros3.go >ma2616/raw/engine.blob
root="$PWD/ma2616"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2616/{control,src}/{zeros3,zeros3_df88_test,ma2616_test}.go);$GOMAXPROCS"
for s in control src;do
  if [ ! -x "$root/tmp/verify-$s" ];then rm -f "$root/raw/build-$s.log.build-$s.sha256";fi
  (cd "$root/$s";run_phase "build-$s" "$root/raw/build-$s.log" go test -c -o "$root/tmp/verify-$s")
done
fixture(){
  local p
  p="$(mktemp -d "$root/tmp/store.XXXXXX")"
  if MA2616_STORE="$p" "$root/tmp/verify-control" -test.v -test.run '^TestMA2616Fixture$' -test.timeout=160s;then
    printf '%s\n' "$p" >"$root/tmp/fixture.path"
  else
    return 1
  fi
}
if [ ! -f "$root/tmp/fixture.path" ];then rm -f "$root/raw/fixture.log.fixture.sha256";fi
run_phase fixture "$root/raw/fixture.log" fixture
export MA2616_STORE="$(cat "$root/tmp/fixture.path")"
case "$MA2616_STORE" in "$root"/tmp/store.*) test -d "$MA2616_STORE";; *) exit 2;;esac
key="$AUDIT_INPUT_KEY"
for cap in 3000MiB 128MiB;do for rep in 0 1;do for j in 0 1 2;do
 arm=$(((j+rep)%3))
 exe="$root/tmp/verify-control";if [ "$arm" = 2 ];then exe="$root/tmp/verify-src";fi
 AUDIT_INPUT_KEY="$key;$cap;$arm" MA2616_ARM="$arm" GOMEMLIMIT="$cap" run_phase proof "$root/raw/$cap-$rep-$arm.log" "$exe" -test.v -test.run '^TestMA2616ProofPeak$' -test.timeout=160s
done;done;done
grep -h 'MA2616 arm=' "$root"/raw/*MiB-*.log >"$root/raw/paired.txt"
test "$(wc -l <"$root/raw/paired.txt")" = 12
test "$(sed -n 's/^.*report=//p' "$root/raw/paired.txt"|sort -u|wc -l)" = 1
printf '0\n' >"$root/run.exit"
