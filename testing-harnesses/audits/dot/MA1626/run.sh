#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
if [ "$(df -B1 . | awk 'NR==2{print $4}')" -lt 1450000000 ]; then python3 maintenance-0044/cache_trim.py "$d/cache"; fi
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma1626/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false"
. ./recovery-df67/audit/run-tools/run_phase.sh
base="$PWD/recovery-df7374/src"; test "$(git hash-object "$base/zeros3.go")" = e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma1626/src/;done
cp ma1625/ma1625_test.go ma1626/ma1626_test.go ma1626/src/
if [ ! -f ma1626/staged.exit ];then
 cp "$base/zeros3.go" ma1626/src/
 python3 ma1625/generate.py ma1626/src/zeros3.go
 gofmt -w ma1626/src/zeros3.go
 cp ma1626/src/zeros3.go ma1626/tmp/before.go
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1626/src/zeros3.go)"
 (cd ma1626/src;run_phase producer ../raw/producer-update.log env ZEROS3_PRODUCER_UPDATE=1 ../../ma1522/tmp/base.test -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 120s)
 normalize() { sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$1"; }
 cmp <(normalize ma1626/tmp/before.go) <(normalize ma1626/src/zeros3.go)
 cmp <(sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$base/zeros3.go") <(sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' ma1626/src/zeros3.go)
 printf '0\n' >ma1626/staged.exit
fi
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1626/src/zeros3.go >ma1626/manifest-spill-encode-once-df7374.patch || test "$?" = 1
cp "$base/zeros3.go" "$tmp/zeros3.go"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma1626/manifest-spill-encode-once-df7374.patch >ma1626/raw/zero-fuzz.log
cmp "$tmp/zeros3.go" ma1626/src/zeros3.go
cd ma1626/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma1625_test.go ma1626_test.go)"
sel='^Test(MA1626DeferredSegmentSpill|MA1625ManifestFilePublication|DF56OneBarrier|DF45ProducerIdentity)$'
run_phase focused ../raw/focused.log go test -short -v -run "$sel" -count=1 -timeout=180s
test "$(grep -c '^--- PASS: Test' ../raw/focused.log)" = 4
test "$(grep -c 'MA1626 file spill' ../raw/focused.log)" = 4
run_phase race ../raw/race.log go test -race -short -v -run "${sel/|DF45ProducerIdentity/}" -count=1 -timeout=180s
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 3
test "$(grep -c 'MA1626 file spill' ../raw/race.log)" = 4
for arch in amd64 arm64;do
 run_phase "$arch" "../raw/build-$arch.log" bash -c 'set -e; CGO_ENABLED=0 GOOS=linux GOARCH="$1" go build -o "$2" zeros3.go; go version -m "$2"; sha256sum "$2"; rm "$2"' -- "$arch" "../tmp/zeros3-$arch"
 grep -F "GOARCH=$arch" "../raw/build-$arch.log" >/dev/null
done
printf '0\n' >../run.exit
