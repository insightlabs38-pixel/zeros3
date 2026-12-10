#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
exit_path="$PWD/ma1111/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1106/run.exit)" = 0
sha256sum -c ma1106/raw/source-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1111/tmp"
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1106/src/zeros3.go)"
for arch in amd64 arm64;do
 b="ma1111/tmp/zeros3-linux-$arch"
 log="ma1111/raw/$arch.log"
 if [ ! -s "$b" ];then rm -f "$log.build.sha256";fi
 run_phase build "$log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -o "$b" ma1106/src/zeros3.go
 test -s "$b"
done
sha256sum ma1111/tmp/zeros3-linux-* >ma1111/raw/binary-pins.txt
file ma1111/tmp/zeros3-linux-* >ma1111/raw/binary-types.txt
