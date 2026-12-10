#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma840/run.exit ] && [ "$(cat ma840/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma840/run.exit.tmp;mv ma840/run.exit.tmp ma840/run.exit' EXIT
test "$(cat ma833/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma840/tmp"
python ma840/generate.py
gofmt -w ma840/src/{zeros3.go,ma840_test.go}
(cd ma840/src;go test -c -o ../screen.test)>ma840/raw/compile.log 2>&1
for f in git-ofs libarchive-ofs git-ref libarchive-ref sha256-ofs;do
 export MA840_FIXTURE="$f"
 rmax=7;[ "$f" = sha256-ofs ] && rmax=1
 for ((r=0;r<rmax;r++));do
  for j in 0 1 2 3;do
   m=$(((r+j)%4))
   (cd ma840/src;MA840_MODE=$m ../screen.test -test.v -test.run '^TestMA840NativeGitRead$' -test.timeout=48s)>ma840/raw/"$f"-"$r"-"$m".log 2>&1
  done
 done
done
