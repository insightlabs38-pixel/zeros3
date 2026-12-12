#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2451/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2451/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
. ./run-tools/run_build_phase.sh
export AUDIT_BUILD_TMP="$tmp"
test "$(cat ma2449/run.exit)" = 0
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr621/corpus; sha256sum -c checks-2328.sha256)
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2451/src/; done
rm -f ma2451/src/zeros3.go
cp "$base/zeros3.go" ma2451/src/
python3 ma2449/generate.py ma2451/src/zeros3.go "$tmp/variant.go"
python3 ma2451/select.py ma2451/src/zeros3.go "$tmp/variant.go" ma2451/src/stock_snapshot_test.go
cp ma2451/ma2451_test.go ma2451/src/
python3 - <<'PY_FIXTURE'
from pathlib import Path
s=Path("ma2449/ma2449_test.go").read_text()
a=s.index('func ma2449Fixture(')
b=s.index('func TestMA2449WarmSnapshotPageBytes(',a)
Path("ma2451/src/snapshot_fixture_test.go").write_text('package main\nimport("crypto/sha256";"encoding/hex";"fmt";"os";"path/filepath";"slices";"testing";"time")\n'+s[a:b])
PY_FIXTURE
gofmt -w ma2451/src/{zeros3,ma2451_test,stock_snapshot_test,snapshot_fixture_test}.go
cp ma2451/src/zeros3.go "$tmp/unsealed.go"
launcher="$(bash run-tools/pinned-producer-df84-85-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
(cd ma2451/src; ZEROS3_PRODUCER_UPDATE=1 "$launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2451/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2451/src/zeros3.go) <(normalize "$tmp/unsealed.go")
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2451/src/zeros3.go || [[ $? == 1 ]]) >ma2451/df84-85-snapshot-page-compare-scratch.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2451/df84-85-snapshot-page-compare-scratch.patch
cmp "$tmp/zeros3.go" ma2451/src/zeros3.go
mkdir -p ma2451/src/testdata/fb11
test "$(git hash-object ma2451/fixture/snapshot-index.hex)" = 197430559abffa4ace07084d7336e7144c4f5a41
cp ma2451/fixture/snapshot-index.hex ma2451/src/testdata/fb11/
cd ma2451/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2451_test.go stock_snapshot_test.go snapshot_fixture_test.go testdata/fb11/snapshot-index.hex "$LR631_CORPUS"/checks-2328.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2451SharedSnapshotPageNoOverwrite|DF45ProducerIdentity|FB11SnapshotPageIndexGolden|FB11SnapshotPagesAndPortableCompatibility|FB11SnapshotPageSweepRandomized|FB11DeltaChangesOnly|FB11DeltaMetadataScalesWithChanges)$' -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2451SharedSnapshotPageNoOverwrite|FB11SnapshotPagesAndPortableCompatibility|FB11DeltaChangesOnly)$' -count=1 -timeout=180s
for arch in amd64 arm64; do
 audit_linux_build_phase "$arch" "../raw/build-$arch.log"
done
printf '0\n' >../run.exit
