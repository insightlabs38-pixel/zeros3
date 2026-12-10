#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma842/run.exit ] && [ "$(cat ma842/run.exit)" = 0 ];then exit 0;fi
trap 'rc=$?; printf "%s\n" "$rc" >ma842/run.exit.tmp;mv -f ma842/run.exit.tmp ma842/run.exit' EXIT
test "$(cat ma839/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma842/tmp"
{
 git --version
 sha256sum ma808/inputs/{git,libarchive}.tar.gz
 python ma842/fixtures.py
} >ma842/raw/fixtures.log 2>&1
for arm in base ref;do
 for f in ma842/fixtures/*-h256-*.pack;do cp -f -- "$f" "ma839/$arm/testing-harnesses/z3/gitz3/testdata/";done
 (cd "ma839/$arm"; go test -c -o ../../ma842/"$arm".test)>ma842/raw/compile-"$arm".log 2>&1
done
for f in git-h256-ofs libarchive-h256-ofs git-h256-ref libarchive-h256-ref sha256-ofs sha256-ref;do
 export MA839_FIXTURE="$f"
 testName=NativeGitBuild
 if [[ "$f" = sha256-* ]];then testName=TinyResolve;fi
 for r in 0 1 2 3 4 5 6 7 8 9 10;do
  if ((r%2));then arms="ref base";else arms="base ref";fi
  for arm in $arms;do
   (cd "ma839/$arm"; ../../ma842/"$arm".test -test.v -test.run "^TestMA839${testName}$" -test.timeout=65s)>ma842/raw/"$f"-"$r"-"$arm".log 2>&1
  done
 done
done
