#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
a="$(df -B1 . | awk 'NR==2{print $4}')"; if [ "$a" -lt 1450000000 ];then python3 maintenance-0044/cache_trim.py "$d/cache";fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
cp "$base"/{go.mod,*.go} ma1270/src/
test "$(cat ma1224/run.exit)" = 0
test "$(cat ma1226/run.exit)" = 0
cp ma1224/receipt_test.go ma1270/src/ma1224_test.go
cp ma1270/build_receipt_test.go ma1270/src/ma1226_test.go
cp ma1226/src/ma1226_stock_test.go ma1270/src/ma1226_stock_test.go
cp ma1224/src/zeros3_df23_test.go ma1270/src/zeros3_df23_test.go
sha256sum -c lr430/raw/archives.sha256
sha256sum -c lr442/raw/archives.sha256
sha256sum -c ma1171/raw/archives.sha256
python3 ma1270/generate.py

export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1270/tmp"
gofmt -w ma1270/src/{zeros3,ma1224_test,ma1226_test,ma1226_stock_test,zeros3_df23_test}.go
cp ma1270/src/zeros3.go ma1270/tmp/before.go
(cd ma1270/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1270/raw/stamp.log 2>&1
for f in ma1270/src/zeros3.go ma1270/tmp/before.go;do sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$f" >"${f%.go}.nostamp";done
cmp ma1270/{src/zeros3,tmp/before}.nostamp
for f in ma1270/src/zeros3.go "$base/zeros3.go";do sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$f" >"${f%.go}.sums";done
diff -u "$base/zeros3.sums" ma1270/src/zeros3.sums >ma1270/raw/producer-key-diff.log || [ "$?" = 1 ]
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1270/src/zeros3.go >ma1270/read-index-build-decode-df6970.patch || [ "$?" = 1 ]
diff -u --label a/zeros3_df23_test.go --label b/zeros3_df23_test.go "$base/zeros3_df23_test.go" ma1270/src/zeros3_df23_test.go >>ma1270/read-index-build-decode-df6970.patch || [ "$?" = 1 ]
mkdir -p ma1270/reconstructed
cp "$base"/{zeros3.go,zeros3_df23_test.go} ma1270/reconstructed/
patch --batch --fuzz=0 -p1 -d ma1270/reconstructed <ma1270/read-index-build-decode-df6970.patch >ma1270/raw/zero-fuzz.log
cmp ma1270/{src,reconstructed}/zeros3.go
cmp ma1270/{src,reconstructed}/zeros3_df23_test.go
diff -u --label a/zeros3.go --label b/zeros3.go ma1226/src/zeros3.go ma1270/src/zeros3.go >ma1270/compact-rows-addon-ma1226.patch || [ "$?" = 1 ]
diff -u --label a/zeros3_df23_test.go --label b/zeros3_df23_test.go "ma1226/src/zeros3_df23_test.go" ma1270/src/zeros3_df23_test.go >>ma1270/compact-rows-addon-ma1226.patch || [ "$?" = 1 ]
cp ma1226/src/{zeros3.go,zeros3_df23_test.go} ma1270/addon/
patch --batch --fuzz=0 -p1 -d ma1270/addon <ma1270/compact-rows-addon-ma1226.patch >ma1270/raw/addon-zero-fuzz.log
cmp ma1270/{addon,src}/zeros3.go
cmp ma1270/{addon,src}/zeros3_df23_test.go
sha256sum recovery-df6970/src/zeros3.go ma1270/{src,reconstructed}/zeros3.go >ma1270/raw/source-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1270/src/{zeros3,ma1224_test,ma1226_test,ma1226_stock_test,zeros3_df23_test}.go)"
cd ma1270/src
selection='^Test(DF45ProducerIdentity|MA1224SignedReadIndexes|MA1226IndexBuildPortfolio|DF23ReadIndexParse|DF23RemoteSpanRaw|DF23RemoteSpanBlocked|DF23NativeRemoteSpans|DF22RemoteOffloadReadRecallCollect)$'
run_phase focused ../raw/focused.log go test -short -v -run "$selection" -count=1 -timeout=230s
run_phase race ../raw/race.log go test -race -short -v -run "$selection" -count=1 -timeout=280s
for lane in focused race;do for n in MA1224SignedReadIndexes MA1226IndexBuildPortfolio DF22RemoteOffloadReadRecallCollect;do grep -q "^--- PASS: Test$n " "../raw/$lane.log";done;done
for arch in amd64 arm64;do
 run_phase "$arch" "../raw/build-$arch.log" bash -c 'set -e; CGO_ENABLED=0 GOOS=linux GOARCH="$1" go build -o "$2" zeros3.go; go version -m "$2"; sha256sum "$2"; rm "$2"' -- "$arch" "../tmp/zeros3-$arch"
 grep -F "GOARCH=$arch" "../raw/build-$arch.log" >/dev/null
 grep -F "GOOS=linux" "../raw/build-$arch.log" >/dev/null
done
printf '0\n' >../run.exit
