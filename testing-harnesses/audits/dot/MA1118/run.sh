#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ "$(df -Pk . | tail -1 | tr -s " " | cut -d" " -f4)" -lt 2100000 ];then
 find "$d/cache" -regextype posix-extended -type f -regex '.*/[a-f0-9]{2}/[a-f0-9]{64}-d' -size +28M -mmin +12 -print -delete >>ma953/raw/recomputable-cache-reclamation.txt
fi
if [ -f ma1118/run.exit ] && [ "$(cat ma1118/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1118/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
test "$(cat ma1114/run.exit)" = 0
test "$(cat ma1117/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1118/tmp"
cp ma879/pristine/*_test.go ma1118/src/
cp df6566/pristine/{go.mod,*_test.go} ma1118/src/
cp ma1114/{charge_test,compact_test}.go ma1118/src/
python3 ma1118/generate.py
gofmt -w ma1118/src/{zeros3,ma1118_test,ma1118_sst_test,charge_test,compact_test}.go
cp ma1113/raw/input-pins.txt ma1118/raw/input-pins.txt
test "$(cat ma1113/run.exit)" = 0
sed -E "s|^([0-9a-f]+) +|\1  |" ma1118/raw/input-pins.txt | sha256sum -c - >ma1118/raw/fixture-check.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1118/src/*.go ma1118/raw/input-pins.txt)"
cd ma1118/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1118TwoStructuredKinds$' -count=1 -timeout=160s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1118TwoStructuredKinds$' -count=1 -timeout=185s
