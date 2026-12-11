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
cp "$base"/{go.mod,*.go} ma1386/src/
for stage in ma1375 ma1381 ma1383;do test "$(cat "$stage/run.exit")" = 0;done
export MA1383_RELEASES="$PWD/lr430/inputs"
echo "6766ada7101d292b42b8b15681120acd68effa4a9660935853cf6d61f0d984d4  $MA1383_RELEASES/curl-8.14.1.tar.gz" | sha256sum -c
echo "c6b5c6b086c0df9d3ca3ff5e084c1d0ef909e6038279c71c1c3e985f576ff76a  $MA1383_RELEASES/nginx-1.28.0.tar.gz" | sha256sum -c
python3 ma1386/generate.py

export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1386/tmp"
gofmt -w ma1386/src/{zeros3,ma1375_test,ma1375_fallback_test,ma1381_xml_pool_test,ma1383_release_paths_test,ma1383_baseline_test}.go
cp ma1386/src/zeros3.go ma1386/tmp/before.go
(cd ma1386/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1386/raw/stamp.log 2>&1
for f in ma1386/src/zeros3.go ma1386/tmp/before.go;do sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$f" >"${f%.go}.nostamp";done
cmp ma1386/{src/zeros3,tmp/before}.nostamp
for f in ma1386/src/zeros3.go "$base/zeros3.go";do sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$f" >"${f%.go}.sums";done
diff -u "$base/zeros3.sums" ma1386/src/zeros3.sums >ma1386/raw/producer-key-diff.log || [ "$?" = 1 ]
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1386/src/zeros3.go >ma1386/list-verified-bundle-df7172.patch || [ "$?" = 1 ]
mkdir -p ma1386/reconstructed
cp "$base/zeros3.go" ma1386/reconstructed/
patch --batch --fuzz=0 -p1 -d ma1386/reconstructed <ma1386/list-verified-bundle-df7172.patch >ma1386/raw/zero-fuzz.log
cmp ma1386/{src,reconstructed}/zeros3.go
sha256sum recovery-df7172/src/zeros3.go ma1386/{src,reconstructed}/zeros3.go >ma1386/raw/source-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1386/src/{zeros3,ma1375_test,ma1375_fallback_test,ma1381_xml_pool_test,ma1383_release_paths_test,ma1383_baseline_test}.go)"
cd ma1386/src
selection='^Test(DF45ProducerIdentity|MA1375ConcurrentSignedList|MA1375ListManifestScratch|MA1381Pool|MA1381IdleBound|MA1383ReleasePaths|E2E_FullLifecycle|ListObjectsV2_(Empty|LexicalOrderingAndUnicode|XMLEscaping|EncodingTypeURL|PrefixDelimiterCommonPrefixes|MaxKeysOnePagination|PaginationNoDuplicateOrSkipWithDelimiter)|DF35SmallContextStoreLifecycle|DF44PackCompressorPreparedContext|DF71NewStoreWritesCompact)$'
run_phase focused ../raw/focused.log go test -short -v -run "$selection" -count=1 -timeout=250s
run_phase race ../raw/race.log go test -race -short -v -run "$selection" -count=1 -timeout=300s
for lane in focused race;do for n in MA1375ConcurrentSignedList MA1375ListManifestScratch MA1381Pool MA1381IdleBound MA1383ReleasePaths DF45ProducerIdentity ListObjectsV2_EncodingTypeURL ListObjectsV2_MaxKeysOnePagination;do grep -q "^--- PASS: Test$n " "../raw/$lane.log";done;done
for arch in amd64 arm64;do
 run_phase "$arch" "../raw/build-$arch.log" bash -c 'set -e; CGO_ENABLED=0 GOOS=linux GOARCH="$1" go build -o "$2" zeros3.go; go version -m "$2"; sha256sum "$2"; rm "$2"' -- "$arch" "../tmp/zeros3-$arch"
 grep -F "GOARCH=$arch" "../raw/build-$arch.log" >/dev/null
 grep -F "GOOS=linux" "../raw/build-$arch.log" >/dev/null
done
printf '0\n' >../run.exit
