#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
a="$(df -B1 . | awk 'NR==2{print $4}')"; if [ "$a" -lt 1450000000 ];then python3 maintenance-0044/cache_trim.py "$d/cache";fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df7172/src"
test "$(git hash-object "$base/zeros3.go")" = 6eacd949501922ae8a80a1a84cfdabaf6434440a
cp "$base"/{go.mod,*.go} ma1370/src/
test "$(cat ma1368/run.exit)" = 0
test "$(cat ma1366/run.exit)" = 0
test "$(cat ma1360/run.exit)" = 0
python3 ma1370/generate.py

export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1370/tmp"
gofmt -w ma1370/src/{zeros3,ma1370_test,ma1370_fallback_test}.go
cp ma1370/src/zeros3.go ma1370/tmp/before.go
(cd ma1370/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1370/raw/stamp.log 2>&1
for f in ma1370/src/zeros3.go ma1370/tmp/before.go;do sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$f" >"${f%.go}.nostamp";done
cmp ma1370/{src/zeros3,tmp/before}.nostamp
for f in ma1370/src/zeros3.go "$base/zeros3.go";do sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$f" >"${f%.go}.sums";done
diff -u "$base/zeros3.sums" ma1370/src/zeros3.sums >ma1370/raw/producer-key-diff.log || [ "$?" = 1 ]
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1370/src/zeros3.go >ma1370/list-scoped-combined-df7172.patch || [ "$?" = 1 ]
mkdir -p ma1370/reconstructed
cp "$base/zeros3.go" ma1370/reconstructed/
patch --batch --fuzz=0 -p1 -d ma1370/reconstructed <ma1370/list-scoped-combined-df7172.patch >ma1370/raw/zero-fuzz.log
cmp ma1370/{src,reconstructed}/zeros3.go
sha256sum recovery-df7172/src/zeros3.go ma1370/{src,reconstructed}/zeros3.go >ma1370/raw/source-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1370/src/{zeros3,ma1370_test,ma1370_fallback_test}.go)"
cd ma1370/src
selection='^Test(DF45ProducerIdentity|MA1370ConcurrentSignedList|MA1370ListManifestScratch|E2E_FullLifecycle|ListObjectsV2_(Empty|LexicalOrderingAndUnicode|XMLEscaping|EncodingTypeURL|PrefixDelimiterCommonPrefixes|MaxKeysOnePagination|PaginationNoDuplicateOrSkipWithDelimiter)|DF71NewStoreWritesCompact)$'
run_phase focused ../raw/focused.log go test -short -v -run "$selection" -count=1 -timeout=250s
run_phase race ../raw/race.log go test -race -short -v -run "$selection" -count=1 -timeout=300s
for lane in focused race;do for n in MA1370ConcurrentSignedList MA1370ListManifestScratch DF45ProducerIdentity ListObjectsV2_EncodingTypeURL ListObjectsV2_MaxKeysOnePagination;do grep -q "^--- PASS: Test$n " "../raw/$lane.log";done;done
for arch in amd64 arm64;do
 run_phase "$arch" "../raw/build-$arch.log" bash -c 'set -e; CGO_ENABLED=0 GOOS=linux GOARCH="$1" go build -o "$2" zeros3.go; go version -m "$2"; sha256sum "$2"; rm "$2"' -- "$arch" "../tmp/zeros3-$arch"
 grep -F "GOARCH=$arch" "../raw/build-$arch.log" >/dev/null
 grep -F "GOOS=linux" "../raw/build-$arch.log" >/dev/null
done
printf '0\n' >../run.exit
