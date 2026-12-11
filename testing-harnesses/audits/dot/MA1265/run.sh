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
cp "$base"/{go.mod,*.go} ma1265/src/
test "$(cat ma1258/run.exit)" = 0
test "$(cat ma1257/run.exit)" = 0
test "$(cat ma1248/run.exit)" = 0
cp ma1258/src/ma1258_test.go ma1265/src/
cp ma1248/src/ma1248_test.go ma1265/src/
cp ma1257/receipt_test.go ma1265/src/ma1257_test.go
sha256sum -c lr430/raw/archives.sha256
sha256sum -c ma1171/raw/archives.sha256
python3 ma1265/generate.py

export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1265/tmp"
gofmt -w ma1265/src/{zeros3,ma1257_test,ma1258_test,ma1248_test}.go
cp ma1265/src/zeros3.go ma1265/tmp/before.go
(cd ma1265/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1265/raw/stamp.log 2>&1
for f in ma1265/src/zeros3.go ma1265/tmp/before.go;do sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$f" >"${f%.go}.nostamp";done
cmp ma1265/{src/zeros3,tmp/before}.nostamp
for f in ma1265/src/zeros3.go "$base/zeros3.go";do sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$f" >"${f%.go}.sums";done
diff -u "$base/zeros3.sums" ma1265/src/zeros3.sums >ma1265/raw/producer-key-diff.log || [ "$?" = 1 ]
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1265/src/zeros3.go >ma1265/offload-planner-and-single-put-df6970.patch || [ "$?" = 1 ]
mkdir -p ma1265/reconstructed
cp "$base/zeros3.go" ma1265/reconstructed/
patch --batch --fuzz=0 -p1 -d ma1265/reconstructed <ma1265/offload-planner-and-single-put-df6970.patch >ma1265/raw/zero-fuzz.log
cmp ma1265/{src,reconstructed}/zeros3.go
diff -u --label a/zeros3.go --label b/zeros3.go ma1258/src/zeros3.go ma1265/src/zeros3.go >ma1265/single-put-addon-ma1258.patch || [ "$?" = 1 ]
cp ma1258/src/zeros3.go ma1265/addon/
patch --batch --fuzz=0 -p1 -d ma1265/addon <ma1265/single-put-addon-ma1258.patch >ma1265/raw/addon-zero-fuzz.log
cmp ma1265/{addon,src}/zeros3.go
sha256sum recovery-df6970/src/zeros3.go ma1265/{src,reconstructed}/zeros3.go >ma1265/raw/source-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1265/src/{zeros3,ma1257_test,ma1258_test,ma1248_test}.go)"
cd ma1265/src
selection='^Test(DF45ProducerIdentity|MA1258CohortIDs|MA1258OrdinaryCohorts|MA1257OrdinaryPackUpload|MA1248SparseGuardBounds|DF22RemoteOffloadReadRecallCollect|DF23DiskCacheRestart|DF55DeepVerifyFewGetsAndExact)$'
run_phase focused ../raw/focused.log go test -short -v -run "$selection" -count=1 -timeout=210s
run_phase race ../raw/race.log go test -race -short -v -run "$selection" -count=1 -timeout=270s
for lane in focused race;do for n in MA1258OrdinaryCohorts MA1257OrdinaryPackUpload MA1248SparseGuardBounds DF22RemoteOffloadReadRecallCollect DF45ProducerIdentity;do grep -q "^--- PASS: Test$n " "../raw/$lane.log";done;done
for arch in amd64 arm64;do
 run_phase "$arch" "../raw/build-$arch.log" bash -c 'set -e; CGO_ENABLED=0 GOOS=linux GOARCH="$1" go build -o "$2" zeros3.go; go version -m "$2"; sha256sum "$2"; rm "$2"' -- "$arch" "../tmp/zeros3-$arch"
 grep -F "GOARCH=$arch" "../raw/build-$arch.log" >/dev/null
 grep -F "GOOS=linux" "../raw/build-$arch.log" >/dev/null
done
printf '0\n' >../run.exit
