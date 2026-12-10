#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma823/run.exit.tmp; mv -f ma823/run.exit.tmp ma823/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma823/tmp" MA823_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma823/source/{ma823_test.go,zeros3.go}
(cd ma823/source;go test -c -o ../screen.test)>ma823/raw/compile.log 2>&1
(cd ma823/source; ../screen.test -test.v -test.run '^TestMA823NativeSetup$' -test.timeout=300s )>ma823/raw/matrix.log 2>&1

for m in 0 1 2 3;do
 export MA823_PROFILE_MODE="$m" MA823_PROFILE_PATH="$PWD/ma823/tmp/cpu-$m.pprof"
 (cd ma823/source; ../screen.test -test.v -test.run '^TestMA823FixedEarlyProfile$' -test.timeout=75s)>ma823/raw/profile-$m.log 2>&1
 go tool pprof -top -nodecount=20 ma823/screen.test "ma823/tmp/cpu-$m.pprof">ma823/raw/cpu-$m.txt
done
