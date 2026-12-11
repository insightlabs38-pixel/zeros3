#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 2400 9
a="$(df -B1 . | awk 'NR==2{print $4}')";if [ "$a" -lt 1450000000 ];then python3 maintenance-0044/cache_trim.py "$d/cache";fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df7374/src"
test "$(git hash-object "$base/zeros3.go")" = e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1617/tmp"
. ./recovery-df67/audit/run-tools/run_phase.sh
if [ ! -f ma1617/staged.exit ];then
 cp "$base"/{go.mod,*.go} ma1617/src/
 python3 ma1617/generate.py
 gofmt -w ma1617/src/zeros3.go
 cp ma1617/src/zeros3.go ma1617/tmp/before.go
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1617/src/zeros3.go)"
 (cd ma1617/src;run_phase producer ../raw/producer-update.log env ZEROS3_PRODUCER_UPDATE=1 ../../ma1522/tmp/base.test -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 120s)
 normalize() { sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$1"; }
 cmp <(normalize ma1617/tmp/before.go) <(normalize ma1617/src/zeros3.go)
 cmp <(sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$base/zeros3.go") <(sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' ma1617/src/zeros3.go)
 printf '0\n' >ma1617/staged.exit
fi
cp ma1617/ma1617_test.go ma1612/ma1612_test.go ma1617/src/
gofmt -w ma1617/src/ma1617_test.go
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1617/src/zeros3.go >ma1617/multipart-pagination-df7374.patch || test "$?" = 1
cp "$base/zeros3.go" "$buildtmp/zeros3.go"
patch --batch --fuzz=0 -d "$buildtmp" -p1 <ma1617/multipart-pagination-df7374.patch >ma1617/raw/zero-fuzz.log
cmp "$buildtmp/zeros3.go" ma1617/src/zeros3.go
export MA1617_WORKSPACE="$PWD"
cd ma1617/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma1617_test.go ma1612_test.go )"
sel='^Test(MA1617FlatPagesAfterRestart|MA1612PartPagesAfterRestart|ListParts_Pagination_RestartThenPaginate|ListParts_Pagination_OverwrittenPartNoDuplicate|ListMultipartUploads_Pagination_Matrix|ListMultipartUploads_Pagination_RestartStableOrdering|ListMultipartUploads_Delimiter_MultiCharacter|ListMultipartUploads_Delimiter_UnicodeAndRepeatedSlashes|ListMultipartUploads_Pagination_CommonPrefixBoundary|ListMultipartUploads_Scale_1200Traversal|DF45ProducerIdentity)$'
run_phase focused ../raw/focused.log go test -short -v -run "$sel" -count=1 -timeout=180s
test "$(grep -c '^--- PASS: Test' ../raw/focused.log)" = 11
test "$(grep -c 'MA1617 exact' ../raw/focused.log)" = 1
run_phase race ../raw/race.log go test -race -short -v -run "${sel/|DF45ProducerIdentity/}" -count=1 -timeout=180s
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 10
test "$(grep -c 'MA1617 exact' ../raw/race.log)" = 1
for arch in amd64 arm64;do
 run_phase "$arch" "../raw/build-$arch.log" bash -c 'set -e; CGO_ENABLED=0 GOOS=linux GOARCH="$1" go build -o "$2" zeros3.go; go version -m "$2"; sha256sum "$2"; rm "$2"' -- "$arch" "../tmp/zeros3-$arch"
 grep -F "GOARCH=$arch" "../raw/build-$arch.log" >/dev/null
done
printf '0\n' >../run.exit
