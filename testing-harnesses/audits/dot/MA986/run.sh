#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma986/run.exit ] && [ "$(cat ma986/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma986/run.exit.tmp; mv ma986/run.exit.tmp ma986/run.exit' EXIT
test "$(cat ma984/run.exit)" = 0
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
sha256sum -c ma982/raw/input-pins.txt >ma986/raw/input-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma986/tmp"
if ! [ -s ma986/raw/binary.sha ] || ! sha256sum -c ma986/raw/binary.sha >/dev/null 2>&1;then
 cp ma879/pristine/*_test.go ma986/src/
 cp df6566/pristine/{go.mod,*_test.go} ma986/src/
 python3 ma986/generate.py
 gofmt -w ma986/src/{zeros3.go,ma986_test.go}
 (cd ma986/src;go test -c -o ../bench.test)>ma986/raw/build.log 2>&1
 sha256sum ma986/bench.test >ma986/raw/binary.sha
fi
arms=(baseline-a baseline-b batch prefix prefix-batch)
for r in {0..4};do
 if ((r%2));then fixtures=(1024 512);else fixtures=(512 1024);fi
 for f in "${fixtures[@]}";do
  if (((r/2)%2));then layouts=(packed loose);else layouts=(loose packed);fi
  for layout in "${layouts[@]}";do
   for i in {0..4};do
    a="${arms[$(((r+i)%5))]}"
    out="ma986/raw/$r-$f-$layout-$a.log"
    if [ -s "$out" ] && grep -q '^PASS$' "$out";then continue;fi
    (cd ma986/src; MA986_FIXTURE="$f" MA986_LAYOUT="$layout" MA986_ARM="$a" ../bench.test -test.short -test.v -test.run '^TestMA986Manifest$' -test.timeout=75s)>"$out.pending" 2>&1
    mv "$out.pending" "$out"
   done
  done
 done
done
