#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1200 9
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma1681/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
base="$PWD/recovery-df7778"; test "$(git hash-object "$base/zeros3.go")" = 4eda202b6796f965c3d532772ecff10648ae3a61
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma1681/src/; done
cp "$base/zeros3.go" ma1681/src/
cp ma1681/*_test.go ma1681/src/
python3 ma1681/generate.py ma1681/src/zeros3.go
gofmt -w ma1681/src/zeros3.go
cp ma1681/src/zeros3.go ma1681/tmp/before.go
(cd ma1681/src;ZEROS3_PRODUCER_UPDATE=1 ../../ma1634/tmp/launcher.test -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma1681/raw/producer.log 2>&1
normalize() { sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$1"; }
cmp <(normalize ma1681/src/zeros3.go) <(normalize ma1681/tmp/before.go)
cmp <(sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$base/zeros3.go") <(sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' ma1681/src/zeros3.go)
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1681/src/zeros3.go >ma1681/df7778-list-and-compressed-scratch.patch || test "$?" = 1
cp "$base/zeros3.go" "$tmp/zeros3.go"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma1681/df7778-list-and-compressed-scratch.patch >ma1681/raw/zero-fuzz.log
cmp "$tmp/zeros3.go" ma1681/src/zeros3.go
test "$(cat ma1680/run.exit)" = 0
diff -u --label a/zeros3.go --label b/zeros3.go ma1680/src/zeros3.go ma1681/src/zeros3.go >ma1681/ma1680-add-compressed-scratch.patch || test "$?" = 1
cp ma1680/src/zeros3.go "$tmp/zeros3.go"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma1681/ma1680-add-compressed-scratch.patch >ma1681/raw/zero-fuzz-incremental.log
cmp "$tmp/zeros3.go" ma1681/src/zeros3.go
cd ma1681/src
sel='^Test(MA1674PrivateListRecordScratch|MA1681PrivateCompressedListScratch|MA1667PlainFirstPageCapacity|MA1675ScratchCapDoesNotRetainOversize|DF68ListObjectsV2MatchesIncumbent|DF68ListObjectsV2ManifestError|DF77SuffixMatchesReplay|ListObjectsV2_.*|DF45ProducerIdentity)$'
go test -short -v -run "$sel" -count=1 -timeout=150s >../raw/focused.log 2>&1
test "$(grep -c '^--- PASS: Test' ../raw/focused.log)" = 18
go test -race -short -v -run "${sel/|DF45ProducerIdentity/}" -count=1 -timeout=150s >../raw/race.log 2>&1
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 17
for a in amd64 arm64;do
 CGO_ENABLED=0 GOOS=linux GOARCH="$a" go build -o "../tmp/zeros3-$a" zeros3.go
 go version -m "../tmp/zeros3-$a" >"../raw/build-$a.log"
 sha256sum "../tmp/zeros3-$a" >>"../raw/build-$a.log"
 rm "../tmp/zeros3-$a"
done
printf '0\n' >../run.exit
