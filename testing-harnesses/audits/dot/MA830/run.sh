#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 600 9
if [ -f ma830/run.exit ] && [ "$(cat ma830/run.exit)" = 0 ];then exit 0;fi
trap 'rc=$?; printf "%s\n" "$rc" >ma830/run.exit.tmp;mv -f ma830/run.exit.tmp ma830/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma830/tmp"
test "$(cat ma829/qualify.exit)" = 0
cp ma829/source/zeros3.go ma830/source/zeros3.go
(cd ma830/source;go test -c -o ../screen.test)>ma830/raw/compile.log 2>&1
for f in git-ofs libarchive-ref;do for m in parse resolve;do
 export MA830_FIXTURE="$f" MA830_MODE="$m" MA830_PATH="$PWD/ma830/tmp/$f-$m.pprof"
 (cd ma830/source;../screen.test -test.v -test.run '^TestMA830GitPostInflaterProfile$' -test.timeout=85s)>ma830/raw/"$f-$m".log 2>&1
 go tool pprof -top -nodecount=24 ma830/screen.test "$MA830_PATH">ma830/raw/"$f-$m".txt
done;done
