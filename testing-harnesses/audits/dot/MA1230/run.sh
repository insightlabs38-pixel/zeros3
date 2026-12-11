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
test "$(cat ma1181/run.exit)" = 0
cp "$base"/{go.mod,*.go} ma1230/src/
test "$(cat ma1208/run.exit)" = 0
test "$(cat ma1216/run.exit)" = 0
cp ma1208/receipt_test.go ma1230/src/ma1208_test.go
cp ma1216/receipt_test.go ma1230/src/ma1216_test.go
sha256sum -c lr430/raw/archives.sha256
sha256sum -c lr442/raw/archives.sha256
sha256sum -c ma1171/raw/archives.sha256
python3 ma1230/generate.py

export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1230/tmp"
gofmt -w ma1230/src/zeros3.go
cp ma1230/src/zeros3.go ma1230/tmp/before.go
(cd ma1230/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1230/raw/stamp.log 2>&1
for f in ma1230/src/zeros3.go ma1230/tmp/before.go;do sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$f" >"${f%.go}.nostamp";done
cmp ma1230/{src/zeros3,tmp/before}.nostamp
for f in ma1230/src/zeros3.go "$base/zeros3.go";do sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$f" >"${f%.go}.sums";done
diff -u "$base/zeros3.sums" ma1230/src/zeros3.sums >ma1230/raw/producer-key-diff.log || [ "$?" = 1 ]
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1230/src/zeros3.go >ma1230/disk-frame-portfolio-df6970.patch || [ "$?" = 1 ]
mkdir -p ma1230/reconstructed
cp "$base/zeros3.go" ma1230/reconstructed/
patch --batch --fuzz=0 -p1 -d ma1230/reconstructed <ma1230/disk-frame-portfolio-df6970.patch >ma1230/raw/zero-fuzz.log
cmp ma1230/{src,reconstructed}/zeros3.go
diff -u --label a/zeros3.go --label b/zeros3.go ma1208/src/zeros3.go ma1230/src/zeros3.go >ma1230/probe-frame-addon-ma1208.patch || [ "$?" = 1 ]
mkdir -p ma1230/addon
cp ma1208/src/zeros3.go ma1230/addon/
patch --batch --fuzz=0 -p1 -d ma1230/addon <ma1230/probe-frame-addon-ma1208.patch >ma1230/raw/addon-zero-fuzz.log
cmp ma1230/{addon,src}/zeros3.go
sha256sum recovery-df6970/src/zeros3.go ma1230/{src,reconstructed}/zeros3.go >ma1230/raw/source-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1230/src/{zeros3,ma1208_test,ma1216_test}.go)"
cd ma1230/src
run_phase focused ../raw/focused.log go test -short -v -run '^Test(DF45ProducerIdentity|MA1208SignedCacheFrame|MA1208SlotWire|MA1216SparseProbe|MA1216ProbeOwnership|DF23DiskCacheRestart|DF23DiskCacheEviction|DF23DiskCacheCorruption|DF23DiskCacheTorn|DF22RemoteOffloadReadRecallCollect)$' -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(DF45ProducerIdentity|MA1208SignedCacheFrame|MA1208SlotWire|MA1216SparseProbe|MA1216ProbeOwnership|DF23DiskCacheRestart|DF23DiskCacheEviction|DF23DiskCacheCorruption|DF23DiskCacheTorn|DF22RemoteOffloadReadRecallCollect)$' -count=1 -timeout=240s
for lane in focused race;do for n in MA1208SignedCacheFrame MA1208SlotWire MA1216SparseProbe MA1216ProbeOwnership DF23DiskCacheRestart DF22RemoteOffloadReadRecallCollect;do grep -q "^--- PASS: Test$n " "../raw/$lane.log";done;done
for arch in amd64 arm64;do
 run_phase "$arch" "../raw/build-$arch.log" bash -c 'set -e; CGO_ENABLED=0 GOOS=linux GOARCH="$1" go build -o "$2" zeros3.go; go version -m "$2"; sha256sum "$2"; rm "$2"' -- "$arch" "../tmp/zeros3-$arch"
 grep -F "GOARCH=$arch" "../raw/build-$arch.log" >/dev/null
 grep -F "GOOS=linux" "../raw/build-$arch.log" >/dev/null
done
printf '0\n' >../run.exit
