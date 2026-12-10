#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma953/run.exit ] && [ "$(cat ma953/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma953/run.exit.tmp; mv ma953/run.exit.tmp ma953/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma953/tmp"
for arm in minimal full;do
 cp ma879/pristine/{go.mod,zeros3.go} ma953/"$arm"/
 cp ma953/ma953_test.go ma953/"$arm"/
 if [ "$arm" = full ];then cp ma879/pristine/*_test.go ma953/"$arm"/;fi
 (cd ma953/"$arm";/usr/bin/time -f 'wall=%e user=%U sys=%S maxrss_kib=%M' go test -c -o "../$arm.test")>"ma953/raw/$arm.build.log" 2>&1
 (cd ma953/"$arm";"../$arm.test" -test.v -test.run '^TestMA953NativeGitDigest$' -test.short)>"ma953/raw/$arm.test.log" 2>&1
 printf 'arm=%s artifact=%s testfiles=%s stagedtestbytes=%s\n' "$arm" "$(stat -c %s "ma953/$arm.test")" "$(find "ma953/$arm" -maxdepth 1 -name '*_test.go'|wc -l)" "$(find "ma953/$arm" -maxdepth 1 -name '*_test.go' -printf '%s\n'|awk '{n+=$1} END{print n}')" >>ma953/raw/costs.txt
 grep 'MA953 name=' "ma953/raw/$arm.test.log" |sed -E 's/^.*MA953 name=/MA953 name=/' >"ma953/raw/$arm.proof.txt"
done
cmp ma953/raw/minimal.proof.txt ma953/raw/full.proof.txt
