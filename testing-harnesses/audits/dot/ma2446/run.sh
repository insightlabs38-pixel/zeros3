#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2446/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2446/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
. ./run-tools/run_build_phase.sh
export AUDIT_BUILD_TMP="$tmp"
test "$(cat ma2441/run.exit)" = 0
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr621/corpus; sha256sum -c checks-2328.sha256)
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2446/src/; done
rm -f ma2446/src/zeros3.go
cp "$base/zeros3.go" ma2446/src/
python3 ma2441/generate.py ma2446/src/zeros3.go "$tmp/variants.go"
python3 ma2446/select.py ma2446/src/zeros3.go "$tmp/variants.go" ma2446/src/stock_pages_test.go
cp ma2446/ma2446_test.go ma2446/src/
python3 - <<'PY_FIXTURE'
from pathlib import Path
s=Path("ma2441/ma2441_test.go").read_text()
a=s.index('func ma2441Refs(')
b=s.index('func TestMA2441MultipartPageBufferBytes(',a)
Path("ma2446/src/page_fixtures_test.go").write_text('package main\nimport("crypto/sha256";"encoding/binary";"encoding/hex";"testing")\n'+s[a:b])
PY_FIXTURE
gofmt -w ma2446/src/{zeros3,ma2446_test,stock_pages_test,page_fixtures_test}.go
cp ma2446/src/zeros3.go "$tmp/unsealed.go"
launcher="$(bash run-tools/pinned-producer-df84-85-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
(cd ma2446/src; ZEROS3_PRODUCER_UPDATE=1 "$launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2446/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2446/src/zeros3.go) <(normalize "$tmp/unsealed.go")
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2446/src/zeros3.go || [[ $? == 1 ]]) >ma2446/df84-85-multipart-page-buffer-reuse.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2446/df84-85-multipart-page-buffer-reuse.patch
cmp "$tmp/zeros3.go" ma2446/src/zeros3.go
mkdir -p ma2446/src/testdata/fb10
test "$(git hash-object ma2446/fixture/part-index.bin.hex)" = 46bcfef9ea6d78e2449b77d1adeebd4ce3fac441
test "$(git hash-object ma2446/fixture/part-leaf.bin.hex)" = 2ae799756b9ad6b11373283672e983a37f8b48b6
cp ma2446/fixture/{part-index.bin.hex,part-leaf.bin.hex} ma2446/src/testdata/fb10/
cd ma2446/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2446_test.go stock_pages_test.go page_fixtures_test.go testdata/fb10/part-index.bin.hex testdata/fb10/part-leaf.bin.hex "$LR631_CORPUS"/checks-2328.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2446MultipartPagePublication|DF45ProducerIdentity|FB10PartPageGoldens|FB10PartPageReplayAndReconciliation|FB10PartPageMultipleLeaves|FB10MultipartFrontierExact|FB10MultipartReplacedPredecessorUsesReader)$' -count=1 -timeout=170s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2446MultipartPagePublication|FB10PartPageReplayAndReconciliation|FB10MultipartFrontierExact)$' -count=1 -timeout=170s
for arch in amd64 arm64; do
 audit_linux_build_phase "$arch" "../raw/build-$arch.log"
done
printf '0\n' >../run.exit
