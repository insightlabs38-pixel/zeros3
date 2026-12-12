#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2367/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2367/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(cat ma2364/run.exit)" = 0
base="$PWD/recovery-df82-83-0796cc9"
test "$(git hash-object "$base/zeros3.go")" = 649a7525f33c60466fbab33a24e5dac106814c97
test "$(git hash-object ma2367/src/zeros3.go)" = e34bc484ece486c65239d2c3bf1eeb387acd15ac
test -s ma2367/raw/producer.log
grep -q '^    --- PASS: TestMA2367PlacementReleasesRetiredMetadata/snapshot-pin-false' ma2367/raw/focus.log.focus.attempt.qAdxXx
grep -q '^    --- FAIL: TestMA2367PlacementReleasesRetiredMetadata/snapshot-pin-true' ma2367/raw/focus.log.focus.attempt.qAdxXx
grep -q '^--- PASS: TestDF45ProducerIdentity' ma2367/raw/focus.log.focus.attempt.qAdxXx
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2367/df82-83-refresh-local-metadata-hints.patch
cmp ma2367/src/zeros3.go "$tmp/zeros3.go"
python3 ma2367/generate-test.py ma2361/ma2361_test.go ma2367/src/ma2367_test.go
gofmt -w ma2367/src/ma2367_test.go
cd ma2367/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2367_test.go);$GOMAXPROCS"
run_phase focus-snapshot ../raw/focus-snapshot.log go test -short -v -run '^TestMA2367PlacementReleasesRetiredMetadata$/^snapshot-pin-true$' -count=1 -timeout=120s
grep -q '^    --- PASS: TestMA2367PlacementReleasesRetiredMetadata/snapshot-pin-true' ../raw/focus-snapshot.log
run_phase race ../raw/race.log go test -race -short -v -run '^Test(DF23(RemoteSpanRaw|DiskCacheRestart)|DF33RemoteIndexCitedDict|MA2367PlacementReleasesRetiredMetadata)$' -count=1 -timeout=180s
for arch in amd64 arm64; do
 run_phase "build-$arch" "../raw/build-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "$tmp/zeros3-$arch" .
done
printf '0\n' >../run.exit
