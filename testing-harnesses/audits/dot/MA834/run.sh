#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 600 9
if [ -f ma834/run.exit ] && [ "$(cat ma834/run.exit)" = 0 ];then exit 0;fi
trap 'rc=$?; printf "%s\n" "$rc" >ma834/run.exit.tmp;mv -f ma834/run.exit.tmp ma834/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma834/tmp"
test "$(cat ma833/qualify.exit)" = 0
cp ma829/source/zeros3.go ma834/base/zeros3.go
cp ma833/source/zeros3.go ma834/leaf/zeros3.go
for d in base leaf;do
 cp ma834/ma834_test.go "ma834/$d/"
 (cd "ma834/$d";go test -c -o ../"$d".test)>ma834/raw/compile-"$d".log 2>&1
done
for f in git-ofs libarchive-ofs git-ref libarchive-ref;do
 export MA834_FIXTURE="$f"
 for r in 0 1 2 3 4 5 6;do
  if ((r%2));then arms="leaf base";else arms="base leaf";fi
  for d in $arms;do
   (cd "ma834/$d";../"$d".test -test.v -test.run '^TestMA834NativeGitBuild$' -test.timeout=60s)>ma834/raw/"$f"-"$r"-"$d".log 2>&1
  done
 done
done
