#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma984/run.exit ] && [ "$(cat ma984/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma984/run.exit.tmp; mv ma984/run.exit.tmp ma984/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
sha256sum -c ma982/raw/input-pins.txt >ma984/raw/input-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma984/tmp"
if ! [ -s ma984/raw/binary.sha ] || ! sha256sum -c ma984/raw/binary.sha >/dev/null 2>&1;then
 cp ma879/pristine/*_test.go ma984/src/
 cp df6566/pristine/{go.mod,*_test.go} ma984/src/
 python3 ma984/generate.py
 gofmt -w ma984/src/{zeros3.go,ma984_test.go}
 (cd ma984/src;go test -c -o ../bench.test)>ma984/raw/build.log 2>&1
 sha256sum ma984/bench.test >ma984/raw/binary.sha
fi
if ! [ -s ma984/raw/prepare.ready ];then
 (cd ma984/src; ../bench.test -test.short -test.v -test.run '^TestMA984Prepare$' -test.timeout=150s)>ma984/raw/prepare.log 2>&1
 sha256sum ma984/raw/prepare.log >ma984/raw/prepare.ready
fi
for r in {0..5};do
 if ((r%2));then fixtures=(1024 512);else fixtures=(512 1024);fi
 for f in "${fixtures[@]}";do
  if (((r/2)%2));then layouts=(packed loose);else layouts=(loose packed);fi
  for layout in "${layouts[@]}";do
   case "$r" in
    0) arms=(baseline-a baseline-b window);;1) arms=(window baseline-b baseline-a);;
    2) arms=(baseline-b window baseline-a);;3) arms=(baseline-a window baseline-b);;
    4) arms=(window baseline-a baseline-b);;5) arms=(baseline-b baseline-a window);;
   esac
   for a in "${arms[@]}";do
    out="ma984/raw/$r-$f-$layout-$a.log"
    if [ -s "$out" ] && grep -q '^PASS$' "$out";then continue;fi
    (cd ma984/src; MA984_FIXTURE="$f" MA984_LAYOUT="$layout" MA984_ARM="$a" ../bench.test -test.short -test.v -test.run '^TestMA984Manifest$' -test.timeout=65s)>"$out.pending" 2>&1
    mv "$out.pending" "$out"
   done
  done
 done
done
