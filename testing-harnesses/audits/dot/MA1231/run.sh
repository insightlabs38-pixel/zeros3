#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
a="$(df -B1 . | awk 'NR==2{print $4}')"; if [ "$a" -lt 1450000000 ];then python3 maintenance-0044/cache_trim.py "$d/cache";fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
cp "$base"/{go.mod,*.go} ma1231/src/
cp ma1231/receipt_test.go ma1231/src/ma1231_test.go
python3 ma1231/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1231/tmp"
gofmt -w ma1231/src/ma1231_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1231/src/{zeros3,ma1231_test}.go)"
cd ma1231/src
run_phase short ../raw/short.log go test -short -v -run '^TestMA1231ShortScanWindows$/^32$/^786432$' -count=1 -timeout=240s
grep -q -- '--- PASS: TestMA1231ShortScanWindows/32/786432 ' ../raw/short.log
for n in 24/1126400 4/6291456;do grep -q -- "--- PASS: TestMA1231ShortScanWindows/$n " ../raw/focused.log.focused.attempt.GgmvVs;done
cat ../raw/focused.log.focused.attempt.GgmvVs ../raw/short.log >../raw/matrix-input.log
printf '0\n' >../run.exit
