#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2385/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2385/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for n in 2375 2377 2379; do test "$(cat ma$n/run.exit)" = 0; done
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr621/corpus; sha256sum -c checks-2328.sha256)
test "$(git hash-object ma2385/src/zeros3.go)" = 30d7e699ef2289c27c02faa0fd2afc3208a2d39c
test -s ma2385/raw/producer.log
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2385/df84-85-remote-follow-ons-plus-bundle-prefetch.patch
cmp "$tmp/zeros3.go" ma2385/src/zeros3.go
python3 ma2385/generate-test.py ma2375/ma2375_test.go ma2379/ma2379_test.go ma2385/src/ma2385_direct_test.go ma2385/src/ma2385_signed_test.go
gofmt -w ma2385/src/ma2385_{direct,signed}_test.go

cd ma2385/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2385_direct_test.go ma2385_signed_test.go "$LR631_CORPUS"/checks-2328.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2385(PrefetchGroupPressure|SignedBundleMemberBoundary)|DF23(RemoteSpanRaw|RemoteSpanBlocked|NativeRemoteSpans)|DF33RemoteIndexCitedDict|DF85SmallPackMerge|DF45ProducerIdentity)$' -count=1 -timeout=200s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2385(PrefetchGroupPressure|SignedBundleMemberBoundary)|DF23RemoteSpanBlocked|DF33RemoteIndexCitedDict)$' -count=1 -timeout=200s
for arch in amd64 arm64; do
 run_phase "build-$arch" "../raw/build-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "$tmp/zeros3-$arch" .
done
printf '0\n' >../run.exit
