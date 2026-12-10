#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(cat ma1132/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1133/tmp"
go version >ma1133/raw/toolchain.txt
sha256sum ma1132/src/zeros3.go >ma1133/raw/source-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(cat ma1133/raw/source-pins.txt)"
for arch in amd64 arm64;do
 bin="ma1133/tmp/zeros3-linux-$arch"
 if [ ! -s "$bin" ];then rm -f "ma1133/raw/$arch.log.build.sha256";fi
 run_phase build "ma1133/raw/$arch.log" env CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -o "$bin" ma1132/src/zeros3.go
 test -s "$bin"
 file "$bin"
done >ma1133/raw/binary-types.txt
sha256sum ma1133/tmp/zeros3-linux-{amd64,arm64} >ma1133/raw/binary-pins.txt
printf '0\n' >ma1133/run.exit
