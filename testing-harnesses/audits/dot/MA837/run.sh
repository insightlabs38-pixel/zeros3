#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma837/run.exit ] && [ "$(cat ma837/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma837/run.exit.tmp;mv ma837/run.exit.tmp ma837/run.exit' EXIT
test "$(cat ma833/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma837/tmp"
python ma837/generate.py
gofmt -w ma837/src/{zeros3.go,ma837_test.go}
(cd ma837/src;go test -c -o ../screen.test)>ma837/raw/compile.log 2>&1
for f in git-ofs libarchive-ofs git-ref libarchive-ref sha256-ofs;do
 export MA837_FIXTURE="$f"
 rmax=7;[ "$f" = sha256-ofs ] && rmax=1
 for ((r=0;r<rmax;r++));do
  for j in 0 1 2 3;do
   m=$(((r+j)%4))
   (cd ma837/src;MA837_MODE=$m ../screen.test -test.v -test.run '^TestMA837NativeGitBuild$' -test.timeout=48s)>ma837/raw/"$f"-"$r"-"$m".log 2>&1
  done
 done
done
