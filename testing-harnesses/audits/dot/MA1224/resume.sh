#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
test "$(cat ma1181/run.exit)" = 0
for f in ma1224/raw/{source-pins.txt,zero-fuzz.log,stamp.log,producer-key-diff.log};do test -e "$f";done
sha256sum -c ma1224/raw/source-pins.txt
test ! -s ma1224/raw/producer-key-diff.log
cmp ma1224/{src,reconstructed}/zeros3.go
cmp ma1224/{src,reconstructed}/zeros3_df23_test.go
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1224/tmp"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1224/src/{zeros3,ma1224_test,zeros3_df23_test}.go)"
cd ma1224/src
run_phase focused ../raw/focused.log go test -short -v -run '^Test(DF45ProducerIdentity|MA1224SignedReadIndexes|DF23ReadIndexParse|DF23RemoteSpanRaw|DF23RemoteSpanBlocked|DF23NativeRemoteSpans|DF22RemoteOffloadReadRecallCollect)$' -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(DF45ProducerIdentity|MA1224SignedReadIndexes|DF23ReadIndexParse|DF23RemoteSpanRaw|DF23RemoteSpanBlocked|DF23NativeRemoteSpans|DF22RemoteOffloadReadRecallCollect)$' -count=1 -timeout=240s
for lane in focused race;do for n in MA1224SignedReadIndexes DF23ReadIndexParse DF23RemoteSpanRaw DF22RemoteOffloadReadRecallCollect;do grep -q "^--- PASS: Test$n " "../raw/$lane.log";done;done
for arch in amd64 arm64;do
 run_phase "$arch" "../raw/build-$arch.log" bash -c 'set -e; CGO_ENABLED=0 GOOS=linux GOARCH="$1" go build -o "$2" zeros3.go; go version -m "$2"; sha256sum "$2"; rm "$2"' -- "$arch" "../tmp/zeros3-$arch"
 grep -F "GOARCH=$arch" "../raw/build-$arch.log" >/dev/null
 grep -F "GOOS=linux" "../raw/build-$arch.log" >/dev/null
done
printf '0\n' >../run.exit
