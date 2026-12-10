#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 600 9
if [ -f ma824/run.exit ] && [ "$(cat ma824/run.exit)" = 0 ];then exit 0;fi

trap 'rc=$?; printf "%s\n" "$rc" >ma824/run.exit.tmp; mv -f ma824/run.exit.tmp ma824/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma824/tmp" MA824_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma824/source/{ma824_test.go,zeros3.go}
(cd ma824/source;go test -c -o ../screen.test)>ma824/raw/compile.log 2>&1
(cd ma824/source; ../screen.test -test.v -test.run '^TestMA824NativeSetup$' -test.timeout=300s )>ma824/raw/matrix.log 2>&1

for m in 0 1 2 3;do
 export MA824_PROFILE_MODE="$m" MA824_PROFILE_PATH="$PWD/ma824/tmp/cpu-$m.pprof"
 (cd ma824/source; ../screen.test -test.v -test.run '^TestMA824FixedEarlyProfile$' -test.timeout=75s)>ma824/raw/profile-$m.log 2>&1
 go tool pprof -top -nodecount=20 ma824/screen.test "ma824/tmp/cpu-$m.pprof">ma824/raw/cpu-$m.txt
done

for i in 1 2;do
 (cd ma824/source; ../screen.test -test.v -test.run '^TestMA824NativeSetup$' -test.timeout=100s)>ma824/raw/repeat-$i.log 2>&1
done
