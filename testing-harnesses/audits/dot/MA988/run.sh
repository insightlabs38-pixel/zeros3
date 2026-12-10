#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma988/run.exit ] && [ "$(cat ma988/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma988/run.exit.tmp; mv ma988/run.exit.tmp ma988/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
sha256sum -c ma982/raw/input-pins.txt >ma988/raw/input-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma988/tmp"
if ! [ -s ma988/raw/binary.sha ] || ! sha256sum -c ma988/raw/binary.sha >/dev/null 2>&1;then
 cp ma879/pristine/*_test.go ma988/src/
 cp df6566/pristine/{go.mod,*_test.go} ma988/src/
 python3 ma988/generate.py
 gofmt -w ma988/src/{zeros3.go,ma988_test.go}
 (cd ma988/src;go test -c -o ../bench.test)>ma988/raw/build.log 2>&1
 sha256sum ma988/bench.test >ma988/raw/binary.sha
fi
for r in {0..5};do
 if ((r%2));then routes=(manifest-gzip-tar explicit-tar-file);else routes=(explicit-tar-file manifest-gzip-tar);fi
 for route in "${routes[@]}";do
  case "$r" in
   0) arms=(baseline-a baseline-b window);;1) arms=(window baseline-b baseline-a);;
   2) arms=(baseline-b window baseline-a);;3) arms=(baseline-a window baseline-b);;
   4) arms=(window baseline-a baseline-b);;5) arms=(baseline-b baseline-a window);;
  esac
  for a in "${arms[@]}";do
   out="ma988/raw/$r-$route-$a.log"
   if [ -s "$out" ] && grep -q '^PASS$' "$out";then continue;fi
   (cd ma988/src; MA988_ARM="$a" ../bench.test -test.short -test.v -test.run "^TestMA988NestedSQLiteFileSource$/^$route$" -test.timeout=100s)>"$out.pending" 2>&1
   mv "$out.pending" "$out"
  done
 done
done
