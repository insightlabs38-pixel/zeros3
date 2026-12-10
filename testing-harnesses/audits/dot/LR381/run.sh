#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma841/run.exit ] && [ "$(cat ma841/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma841/run.exit.tmp;mv ma841/run.exit.tmp ma841/run.exit' EXIT
test "$(cat ma833/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma841/tmp"
cp ma833/source/zeros3.go ma841/src/zeros3.go
gofmt -w ma841/src/{zeros3.go,ma841_test.go}
(cd ma841/src;go test -c -o ../screen.test)>ma841/raw/compile.log 2>&1
for f in git-ofs libarchive-ofs git-ref libarchive-ref sha256-ofs;do
 export MA841_FIXTURE="$f"
 rmax=7;[ "$f" = sha256-ofs ] && rmax=1
 for ((r=0;r<rmax;r++));do
  for j in 0 1 2 3;do
   m=$(((r+j)%4))
   (cd ma841/src;MA841_MODE=$m ../screen.test -test.v -test.run '^TestMA841NativeGitSource$' -test.timeout=48s)>ma841/raw/"$f"-"$r"-"$m".log 2>&1
  done
 done
done
