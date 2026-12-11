#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 2400 9
test "$(cat ma1551/run.exit)" = 0
a="$(df -B1 . | awk 'NR==2{print $4}')";if [ "$a" -lt 1450000000 ];then python3 maintenance-0044/cache_trim.py "$d/cache";fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df7172/src"
test "$(git hash-object "$base/zeros3.go")" = 6eacd949501922ae8a80a1a84cfdabaf6434440a
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1552/tmp"
. ./recovery-df67/audit/run-tools/run_phase.sh
if [ ! -f ma1552/staged.exit ];then
 cp "$base"/{go.mod,*.go} ma1552/src/
 python3 ma1552/generate.py
 gofmt -w ma1552/src/zeros3.go
 cp ma1552/src/zeros3.go ma1552/tmp/before.go
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1552/src/zeros3.go)"
 (export MA1552_WORKSPACE="$PWD"
cd ma1552/src;run_phase producer ../raw/producer-update.log env ZEROS3_PRODUCER_UPDATE=1 ../../ma1522/tmp/base.test -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 120s)
 normalize() { sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$1"; }
 cmp <(normalize ma1552/tmp/before.go) <(normalize ma1552/src/zeros3.go)
 cmp <(sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$base/zeros3.go") <(sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' ma1552/src/zeros3.go)
 printf '0\n' >ma1552/staged.exit
fi
cp ma1524/ma1524_test.go ma1552/ma1552_test.go ma1552/src/;gofmt -w ma1552/src/{ma1524,ma1552}_test.go
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1552/src/zeros3.go >ma1552/remote-prefetch-span-planning-df7172.patch || test "$?" = 1
cp "$base/zeros3.go" "$buildtmp/zeros3.go"
patch --batch --fuzz=0 -d "$buildtmp" -p1 <ma1552/remote-prefetch-span-planning-df7172.patch >ma1552/raw/zero-fuzz.log
cmp "$buildtmp/zeros3.go" ma1552/src/zeros3.go
export MA1552_WORKSPACE="$PWD"
cd ma1552/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma1524_test.go ma1552_test.go "$MA1552_WORKSPACE"/ma1510/corpus/*.tar.xz)"
sel='^Test(MA1552SignedPrefetchReplay|MA1552NormalizedUnion|MA1524SignedPackAndBundle|DF45ProducerIdentity|DF22RemoteOffloadReadRecallCollect|DF23RemoteSpanBlocked|DF23RemoteSpanRaw)$'
run_phase focused ../raw/focused.log go test -short -v -run "$sel" -count=1 -timeout=180s
test "$(grep -c '^--- PASS: Test' ../raw/focused.log)" = 7
test "$(grep -c 'MA1524 exact' ../raw/focused.log)" = 3
grep -q "MA1552 exact" ../raw/focused.log
run_phase race ../raw/race.log go test -race -short -v -run "${sel/DF45ProducerIdentity|/}" -count=1 -timeout=180s
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 6
test "$(grep -c 'MA1524 exact' ../raw/race.log)" = 3
grep -q "MA1552 exact" ../raw/race.log
for arch in amd64 arm64;do
 run_phase "$arch" "../raw/build-$arch.log" bash -c 'set -e; CGO_ENABLED=0 GOOS=linux GOARCH="$1" go build -o "$2" zeros3.go; go version -m "$2"; sha256sum "$2"; rm "$2"' -- "$arch" "../tmp/zeros3-$arch"
 grep -F "GOARCH=$arch" "../raw/build-$arch.log" >/dev/null
done
printf '0\n' >../run.exit
