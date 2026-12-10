#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma953/run.exit ] && [ "$(cat ma953/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma953/run.exit.tmp; mv ma953/run.exit.tmp ma953/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
cat <<'HASHES' | sha256sum -c >ma953/raw/input-pins.txt
f6b82b73e9eb691ab1b47f958e4f9d3595ca97c96a86ca7aed2a0b4555df3e6c  ma820/source/testing-harnesses/z3/gitz3/testdata/git-ofs.pack
d3209c993f3a9d4949593bf4dcfed68e18533153fc4cfff353e59e528089f6d5  ma820/source/testing-harnesses/z3/gitz3/testdata/libarchive-ref.pack
a4970f7f8ff7b4080c7f16748995999addbe99f8b65714f6d32fd33513e377a6  ma820/source/testing-harnesses/z3/gitz3/testdata/sha256-ref.pack
HASHES
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma953/tmp"
for arm in minimal full;do
 if [ -s "ma953/raw/$arm.ready" ] && [ -s "ma953/raw/$arm.proof.txt" ] && [ -s "ma953/raw/$arm.cost.txt" ];then continue;fi
 cp ma879/pristine/{go.mod,zeros3.go} ma953/"$arm"/
 cp ma953/ma953_test.go ma953/"$arm"/
 if [ "$arm" = full ];then cp ma879/pristine/*_test.go ma953/"$arm"/;fi
 (cd ma953/"$arm";/usr/bin/time -f 'wall=%e user=%U sys=%S maxrss_kib=%M' go test -c -o "../$arm.test")>"ma953/raw/$arm.build.log" 2>&1
 (cd ma953/"$arm";"../$arm.test" -test.v -test.run '^TestMA953NativeGitDigest$' -test.short)>"ma953/raw/$arm.test.log" 2>&1
 printf 'arm=%s artifact=%s testfiles=%s stagedtestbytes=%s\n' "$arm" "$(stat -c %s "ma953/$arm.test")" "$(find "ma953/$arm" -maxdepth 1 -name '*_test.go'|wc -l)" "$(find "ma953/$arm" -maxdepth 1 -name '*_test.go' -printf '%s\n'|awk '{n+=$1} END{print n}')" >"ma953/raw/$arm.cost.pending"
 grep 'MA953 name=' "ma953/raw/$arm.test.log" |sed -E 's/^.*MA953 name=/MA953 name=/' >"ma953/raw/$arm.proof.txt"
 mv "ma953/raw/$arm.cost.pending" "ma953/raw/$arm.cost.txt"
 sha256sum "ma953/$arm.test" >"ma953/raw/$arm.ready.pending"
 mv "ma953/raw/$arm.ready.pending" "ma953/raw/$arm.ready"
done
cat ma953/raw/{minimal,full}.cost.txt >ma953/raw/costs.txt
cmp ma953/raw/minimal.proof.txt ma953/raw/full.proof.txt
