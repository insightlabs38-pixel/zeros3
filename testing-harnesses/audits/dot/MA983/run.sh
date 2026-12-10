#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma983/run.exit ] && [ "$(cat ma983/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma983/run.exit.tmp; mv ma983/run.exit.tmp ma983/run.exit' EXIT
test "$(cat ma982/run.exit)" = 0
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
sha256sum -c ma982/raw/input-pins.txt >ma983/raw/fixture-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma983/tmp"
if ! [ -s ma983/raw/binary.sha ] || ! sha256sum -c ma983/raw/binary.sha >/dev/null 2>&1;then
 cp df6566/pristine/go.mod ma983/src/
 python3 ma983/generate.py
 gofmt -w ma983/src/{zeros3.go,ma983_test.go}
 (cd ma983/src;go test -c -o ../bench.test)>ma983/raw/build.log 2>&1
 sha256sum ma983/bench.test >ma983/raw/binary.sha
fi
for i in {0..5};do
 if ((i%2));then fixtures=(4096 1024 512);else fixtures=(512 1024 4096);fi
 for f in "${fixtures[@]}";do
  if (((i/2)%2));then routes=(memory file);else routes=(file memory);fi
  for r in "${routes[@]}";do
   case "$i" in
    0) arms=(baseline-a baseline-b window);;1) arms=(window baseline-b baseline-a);;2) arms=(baseline-b window baseline-a);;
    3) arms=(baseline-a window baseline-b);;4) arms=(window baseline-a baseline-b);;5) arms=(baseline-b baseline-a window);;
   esac
   for a in "${arms[@]}";do
    out="ma983/raw/$i-$f-$r-$a.log"
    if [ -s "$out" ] && grep -q '^PASS$' "$out";then continue;fi
    (cd ma983/src; MA983_FIXTURE="$f" MA983_ROUTE="$r" MA983_ARM="$a" ../bench.test -test.v -test.run '^TestMA983Holdout$' -test.timeout=45s)>"$out.pending" 2>&1
    grep -q 'MA983 fixture=' "$out.pending"
    mv "$out.pending" "$out"
   done
  done
 done
done
