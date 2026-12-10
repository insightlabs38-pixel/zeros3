#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 600 9
if [ -f ma839/run.exit ] && [ "$(cat ma839/run.exit)" = 0 ];then exit 0;fi
trap 'rc=$?; printf "%s\n" "$rc" >ma839/run.exit.tmp;mv -f ma839/run.exit.tmp ma839/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma839/tmp"
test "$(cat ma838/qualify.exit)" = 0
cp ma833/source/zeros3.go ma839/base/zeros3.go
cp ma838/source/zeros3.go ma839/ref/zeros3.go
for d in base ref;do
 cp ma839/ma839_test.go "ma839/$d/"
 (cd "ma839/$d";go test -c -o ../"$d".test)>ma839/raw/compile-"$d".log 2>&1
done
for f in git-ofs libarchive-ofs git-ref libarchive-ref;do
 export MA839_FIXTURE="$f"
 for r in 0 1 2 3 4 5 6;do
  if ((r%2));then arms="ref base";else arms="base ref";fi
  for d in $arms;do
   (cd "ma839/$d";../"$d".test -test.v -test.run '^TestMA839NativeGitBuild$' -test.timeout=60s)>ma839/raw/"$f"-"$r"-"$d".log 2>&1
  done
 done
done
for f in sha1-ofs sha1-ref sha256-ofs sha256-ref;do
 export MA839_FIXTURE="$f"
 for r in 0 1 2 3 4 5 6 7 8 9 10 11 12;do
  if ((r%2));then arms="ref base";else arms="base ref";fi
  for d in $arms;do
   (cd "ma839/$d";../"$d".test -test.v -test.run '^TestMA839TinyResolve$' -test.timeout=24s)>ma839/raw/"$f"-"$r"-"$d".log 2>&1
  done
 done
done
