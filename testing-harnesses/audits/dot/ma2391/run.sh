#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2391/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2391/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(cat ma2388/run.exit)" = 0
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr621/corpus; sha256sum -c checks-2328.sha256)
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2391/src/; done
rm -f ma2391/src/zeros3.go
cp "$base/zeros3.go" ma2391/src/
python3 ma2391/generate.py ma2391/src/zeros3.go
gofmt -w ma2391/src/zeros3.go
cp ma2391/src/zeros3.go "$tmp/unsealed.go"
launcher="$(bash run-tools/pinned-producer-df84-85-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
(cd ma2391/src; ZEROS3_PRODUCER_UPDATE=1 "$launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2391/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2391/src/zeros3.go) <(normalize "$tmp/unsealed.go")
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2391/src/zeros3.go || [[ $? == 1 ]]) >ma2391/df84-85-compact-small-pack-sort.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2391/df84-85-compact-small-pack-sort.patch
cmp "$tmp/zeros3.go" ma2391/src/zeros3.go
cd ma2391/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(DF85(SmallSegmentRent|SmallPackMerge|MergeRunSelection|CrashCuts)|DF45ProducerIdentity)$' -count=1 -timeout=210s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(DF85(SmallPackMerge|MergeRunSelection)|DF23DiskCacheRestart)$' -count=1 -timeout=180s
for arch in amd64 arm64; do
 run_phase "build-$arch" "../raw/build-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "$tmp/zeros3-$arch" .
done
printf '0\n' >../run.exit
