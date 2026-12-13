#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2614/run.exit ]||exit 0
test "$(cat ma2609/run.exit)" = 0
test "$(cat ma2610/run.exit)" = 0
base="$PWD/ma2508/tmp/base"
o="$PWD/ma2601/original/zeros3.go"
test "$(git hash-object "$o")" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2614/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_MAINT_WORKERS=2
. ./run-tools/run_phase.sh
(cd lr735/fixture;sha256sum -c ../raw/archives.sha256)
for s in control src; do
 for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" "ma2614/$s/";done
 cp ma2614/ma2614_test.go ma2601/original/zeros3_df88_test.go "ma2614/$s/"
done
cp "$o" ma2614/control/zeros3.go
python3 ma2609/generate.py "$o" ma2614/tmp/heap.go native
python3 ma2610/generate.py ma2614/tmp/heap.go ma2614/src/zeros3.go prod
gofmt -w ma2614/src/zeros3.go
git hash-object ma2614/src/zeros3.go >ma2614/raw/engine.blob
root="$PWD/ma2614"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2614/{control,src}/{zeros3,zeros3_df88_test,ma2614_test}.go lr735/raw/archives.sha256);$GOMAXPROCS"
for s in control src;do
  if [ ! -x "$root/tmp/verify-$s" ];then rm -f "$root/raw/build-$s.log.build-$s.sha256";fi
  (cd "$root/$s";run_phase "build-$s" "$root/raw/build-$s.log" go test -c -o "$root/tmp/verify-$s")
done
run_phase exact "$root/raw/exact.log" "$root/tmp/verify-src" -test.v -test.run '^(TestDF88WholeWindowsEqualOnePlan|TestDF88WholeDamageBetweenReads|TestDF88DeepChunkCheckScratchReads)$' -test.timeout=180s
export MA2614_OLDER="$PWD/lr735/fixture/curl-8.23.0.tar.gz" MA2614_NEWER="$PWD/lr735/fixture/curl-8.24.0.tar.gz"
fixture(){
  local p
  p="$(mktemp -d "$root/tmp/store.XXXXXX")"
  if MA2614_STORE="$p" "$root/tmp/verify-control" -test.v -test.run '^TestMA2614NativeFixture$' -test.timeout=160s;then
    printf '%s\n' "$p" >"$root/tmp/fixture.path"
  else
    return 1
  fi
}
if [ ! -f "$root/tmp/fixture.path" ];then rm -f "$root/raw/fixture.log.fixture.sha256";fi
run_phase fixture "$root/raw/fixture.log" fixture
export MA2614_STORE="$(cat "$root/tmp/fixture.path")"
case "$MA2614_STORE" in "$root"/tmp/store.*) test -d "$MA2614_STORE";; *) exit 2;;esac
key="$AUDIT_INPUT_KEY"
for cap in 3000MiB 192MiB;do for rep in 0 1;do for j in 0 1 2;do
 arm=$(((j+rep)%3))
 exe="$root/tmp/verify-control";if [ "$arm" = 2 ];then exe="$root/tmp/verify-src";fi
 AUDIT_INPUT_KEY="$key;$cap;$arm" MA2614_ARM="$arm" GOMEMLIMIT="$cap" run_phase proof "$root/raw/$cap-$rep-$arm.log" "$exe" -test.v -test.run '^TestMA2614NativeProof$' -test.timeout=160s
done;done;done
grep -h 'MA2614 arm=' "$root"/raw/*MiB-*.log >"$root/raw/paired.txt"
test "$(wc -l <"$root/raw/paired.txt")" = 12
test "$(sed -n 's/^.*report=//p' "$root/raw/paired.txt"|sort -u|wc -l)" = 1
printf '0\n' >"$root/run.exit"
