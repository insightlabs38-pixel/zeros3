#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2575/run.exit ]||exit 0
test "$(cat ma2570/run.exit)" = 0
base="$PWD/ma2508/tmp/base"
s1="$PWD/ma2570/src-df88/zeros3.go"
test "$(git hash-object "$s1")" = 9ef84a7b3e0ca25f9eb5aa320801fe421fd05a52
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2575/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2575_ARM=fixed
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2575/src/;done
python3 ma2575/generate.py "$s1" ma2575/src/zeros3.go
cp ma2575/{shared_test.go,drain_test.go} ma2575/src/
gofmt -w ma2575/src/{zeros3.go,shared_test.go,drain_test.go}
git hash-object ma2575/src/zeros3.go >ma2575/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2575/src/{zeros3.go,shared_test.go,drain_test.go});$GOMAXPROCS"
cd ma2575/src
run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2575SharedReaderWhileClosingOtherHandle|TestMA2575RootLeaseWaitsOnlyForOwnDrain|TestDF23DiskCacheRestart|TestDF22RemoteRangeFaults|TestDF55DeepVerifyIndependentOfRemoteCache)$' -count=2 -timeout=225s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2575SharedReaderWhileClosingOtherHandle|TestMA2575RootLeaseWaitsOnlyForOwnDrain|TestDF23DiskCacheRestart)$' -count=1 -timeout=155s
printf '0\n' >../run.exit
