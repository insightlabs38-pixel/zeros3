#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma1641/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
base="$PWD/recovery-df7778"; test "$(git hash-object "$base/zeros3.go")" = 4eda202b6796f965c3d532772ecff10648ae3a61
for lane in ma1634 ma1637 ma1639; do test "$(cat "$lane/run.exit")" = 0; done
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma1641/src/; done
cp "$base/zeros3.go" ma1641/src/
cp ma1641/ma1637_test.go ma1639/ma1639_test.go ma1634/ma162{5,6}_test.go ma1641/src/
patches=(ma1634/manifest-spill-encode-once-df7778.patch ma1637/df78-assembly-read-workspace.patch ma1639/df78-no-wait-extra-checksum.patch)
python3 ma1641/compose.py "${patches[@]}"
for file in "${patches[@]}";do
 patch --batch --fuzz=0 -d ma1641/src -p1 <"ma1641/tmp/$(basename "$file")"
done >ma1641/raw/component-apply.log
cp ma1641/src/zeros3.go ma1641/tmp/before.go
(cd ma1641/src;ZEROS3_PRODUCER_UPDATE=1 ../../ma1634/tmp/launcher.test -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma1641/raw/producer.log 2>&1
normalize() { sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$1"; }
cmp <(normalize ma1641/src/zeros3.go) <(normalize ma1641/tmp/before.go)
cmp <(sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$base/zeros3.go") <(sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' ma1641/src/zeros3.go)
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1641/src/zeros3.go >ma1641/df7778-multipart-publication-workspace.patch || test "$?" = 1
cp "$base/zeros3.go" "$tmp/zeros3.go"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma1641/df7778-multipart-publication-workspace.patch >ma1641/raw/zero-fuzz.log
cmp "$tmp/zeros3.go" ma1641/src/zeros3.go
cd ma1641/src
sel='^Test(MA1637MultipartReferences|MA1639ChecksummedMultipart|MA1626DeferredSegmentSpill|DF78ReopenPagedParts|DF45ProducerIdentity)$'
go test -short -v -run "$sel" -count=1 -timeout=150s >../raw/focused.log 2>&1
test "$(grep -c '^--- PASS: Test' ../raw/focused.log)" = 5
go test -race -short -v -run "${sel/|DF45ProducerIdentity/}" -count=1 -timeout=150s >../raw/race.log 2>&1
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 4
for a in amd64 arm64;do
 CGO_ENABLED=0 GOOS=linux GOARCH="$a" go build -o "../tmp/zeros3-$a" zeros3.go
 go version -m "../tmp/zeros3-$a" >"../raw/build-$a.log"
 sha256sum "../tmp/zeros3-$a" >>"../raw/build-$a.log"
 rm "../tmp/zeros3-$a"
done
printf '0\n' >../run.exit
