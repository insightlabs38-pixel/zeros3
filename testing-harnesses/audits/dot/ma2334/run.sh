#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2334/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2334/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df82-83-0796cc9"
test "$(git hash-object "$base/zeros3.go")" = 649a7525f33c60466fbab33a24e5dac106814c97
(cd lr621/corpus && sha256sum -c checks-2328.sha256)
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2334/src/; done
rm -f ma2334/src/zeros3.go; cp "$base/zeros3.go" ma2334/src/
python3 ma2334/generate.py ma2334/src/zeros3.go
python3 ma2334/generate-test.py ma2317/ma2317_test.go ma2334/src/ma2334_test.go
gofmt -w ma2334/src/{zeros3.go,ma2334_test.go}
cp ma2334/src/zeros3.go "$tmp/unsealed.go"
launcher="$(bash run-tools/pinned-producer-df82-83-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
(cd ma2334/src; ZEROS3_PRODUCER_UPDATE=1 "$launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2334/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2334/src/zeros3.go) <(normalize "$tmp/unsealed.go")
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2334/src/zeros3.go || [[ $? == 1 ]]) >ma2334/df82-83-borrowed-range-cache.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2334/df82-83-borrowed-range-cache.patch
cmp "$tmp/zeros3.go" ma2334/src/zeros3.go
cd ma2334/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2334_test.go "$LR631_CORPUS"/checks-2328.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2334(BorrowedSpanLifecycle|WholePriority)|DF23RemoteSpanRaw|DF23DiskCacheRestart|DF45ProducerIdentity)$' -count=1 -timeout=220s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2334(BorrowedSpanLifecycle|WholePriority)|DF23DiskCacheRestart)$' -count=1 -timeout=220s
for arch in amd64 arm64; do
 run_phase "build-$arch" "../raw/build-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "$tmp/zeros3-$arch" .
done
printf '0\n' >../run.exit
