#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma932/run.exit ] && [ "$(cat ma932/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma932/run.exit.tmp;mv ma932/run.exit.tmp ma932/run.exit' EXIT
test "$(cat ma925/qualify.exit)" = 0
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
printf '%s  %s\n' 891f229358f2adb18f39d9aed73d4a6de75fd14dc1c9bcbddfe8b2796f9afab3 ma849/archives/curl-8_10_1.tar.gz | sha256sum -c >ma932/raw/corpus-pin.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma932/tmp"
for arm in base candidate;do
 cp ma879/pristine/{go.mod,*_test.go} ma932/"$arm"/
 cp ma932/ma932_test.go ma932/"$arm"/
 if [ "$arm" = base ];then cp ma925/source/zeros3.go ma932/"$arm"/;else
  python ma932/generate.py
 fi
 (cd ma932/"$arm";go test -c -o "../$arm.test")>"ma932/raw/$arm.build.log" 2>&1
done
for r in $(seq 0 4);do
 if (( r % 2 == 0 ));then arms=(base candidate);else arms=(candidate base);fi
 for arm in "${arms[@]}";do
  mark="ma932/raw/$r-$arm.log"
  if [ ! -f "$mark" ];then
   (cd ma932/"$arm";"../$arm.test" -test.v -test.short -test.run '^TestMA932Stack$' -test.timeout=90s)>"$mark.pending" 2>&1
   mv "$mark.pending" "$mark"
  fi
 done
done
