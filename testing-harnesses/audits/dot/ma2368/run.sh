#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2368/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2368/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(cat ma2366/run.exit)" = 0
base="$PWD/recovery-df82-83-0796cc9"
test "$(git hash-object "$base/zeros3.go")" = 649a7525f33c60466fbab33a24e5dac106814c97
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2368/src/; done
for f in zeros3.go; do rm -f "ma2368/src/$f"; cp "$base/$f" ma2368/src/; done
patch --batch --fuzz=0 -d ma2368/src -p1 <ma2357/df82-83-offload-binary-liveness.patch
test "$(git hash-object ma2368/src/zeros3.go)" = 4b1810a9fba2b7d4dc90d58a714f4833edf42af9
python3 ma2368/generate.py ma2368/src/zeros3.go
cp ma2368/ma2368_test.go ma2368/src/
cp ma2357/ma2357_test.go ma2368/src/
sed -i s/MA2357MixedMetadataOffload/MA2368MixedMetadataOffload/ ma2368/src/ma2357_test.go
gofmt -w ma2368/src/{zeros3.go,ma2368_test.go,ma2357_test.go}
cp ma2368/src/zeros3.go "$tmp/unsealed.go"
launcher="$(bash run-tools/pinned-producer-df82-83-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
(cd ma2368/src; ZEROS3_PRODUCER_UPDATE=1 "$launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2368/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2368/src/zeros3.go) <(normalize "$tmp/unsealed.go")
for name in zeros3.go; do
  (diff -u --label "a/$name" --label "b/$name" "$base/$name" "ma2368/src/$name" || [[ $? == 1 ]])
  cp "$base/$name" "$tmp/"
done >ma2368/df82-83-offload-sparse-metadata-plus-binary.patch
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2368/df82-83-offload-sparse-metadata-plus-binary.patch
for name in zeros3.go; do cmp "$tmp/$name" "ma2368/src/$name"; done
cd ma2368/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2368_test.go ma2357_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(DF22RemoteOffloadReadRecallCollect|DF23(ReadIndexParse|RemoteSpanRaw|RemoteSpanBlocked|DiskCacheRestart|NativeRemoteSpans)|DF33RemoteIndexCitedDict|DF45ProducerIdentity|MA2368(MixedMetadataOffload|MetadataThreshold))$' -count=1 -timeout=200s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(DF23(RemoteSpanRaw|DiskCacheRestart)|DF33RemoteIndexCitedDict|MA2368(MixedMetadataOffload|MetadataThreshold))$' -count=1 -timeout=180s
for arch in amd64 arm64; do
 run_phase "build-$arch" "../raw/build-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "$tmp/zeros3-$arch" .
done
printf '0\n' >../run.exit
