#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2344/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2344/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(cat ma2343/run.exit)" = 0
test "$(cat ma2346/run.exit)" = 0
(cd lr621/corpus && sha256sum -c checks-2328.sha256)
base="$PWD/recovery-df82-83-0796cc9"
test "$(git hash-object "$base/zeros3.go")" = 649a7525f33c60466fbab33a24e5dac106814c97
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2344/src/; done
for f in zeros3.go zeros3_df23_test.go zeros3_df23_cold_linux_test.go; do rm -f "ma2344/src/$f"; cp "$base/$f" ma2344/src/; done
python3 ma2344/generate.py ma2344/src
python3 ma2334/generate-test.py ma2317/ma2317_test.go ma2344/src/ma2334_test.go
gofmt -w ma2344/src/{zeros3.go,zeros3_df23_test.go,zeros3_df23_cold_linux_test.go,ma2340_test.go,ma2334_test.go}
cp ma2344/src/zeros3.go "$tmp/unsealed.go"
launcher="$(bash run-tools/pinned-producer-df82-83-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
(cd ma2344/src; ZEROS3_PRODUCER_UPDATE=1 "$launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2344/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2344/src/zeros3.go) <(normalize "$tmp/unsealed.go")
for name in zeros3.go zeros3_df23_test.go zeros3_df23_cold_linux_test.go; do
  (diff -u --label "a/$name" --label "b/$name" "$base/$name" "ma2344/src/$name" || [[ $? == 1 ]])
  cp "$base/$name" "$tmp/"
done >ma2344/df82-83-remote-read-bundle.patch
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2344/df82-83-remote-read-bundle.patch
for name in zeros3.go zeros3_df23_test.go zeros3_df23_cold_linux_test.go; do cmp "$tmp/$name" "ma2344/src/$name"; done
cd ma2344/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df23_test.go zeros3_df23_cold_linux_test.go ma2340_test.go ma2334_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(DF23(ReadIndexParse|RemoteSpanRaw|DiskCacheEviction|DiskCacheRestart|NativeRemoteSpans)|DF45ProducerIdentity|MA2340VerifiedSidecarLRU|MA2334(BorrowedSpanLifecycle|WholePriority))$' -count=1 -timeout=200s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(DF23DiskCacheRestart|MA2340VerifiedSidecarLRU|MA2334(BorrowedSpanLifecycle|WholePriority))$' -count=1 -timeout=180s
for arch in amd64 arm64; do
 run_phase "build-$arch" "../raw/build-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "$tmp/zeros3-$arch" .
done
printf '0\n' >../run.exit
