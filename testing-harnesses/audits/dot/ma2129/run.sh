#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
[ ! -f ma2129/run.exit ] || exit 0
exec 9>native-stage-0329.lock; flock -w 1800 9
test "$(cat ma2118/run.exit)" = 0
test "$(cat ma2128/run.exit)" = 0
test "$(cat ma2105/run.exit)" = 0
test "$(cat ma2106/run.exit)" = 0
test "$(cat ma2113/run.exit)" = 0
test "$(cat ma2117/run.exit)" = 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df80-81-4074ce8"
test "$(git hash-object "$base/zeros3.go")" = 35aa81b3156f777d4d929b35fd3ea93998caff60
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2129/src/; done
rm -f ma2129/src/{zeros3.go,ma2129_test.go}
cp "$base/zeros3.go" ma2129/src/
if [[ -f ma2110/run.exit ]] && [[ $(cat ma2110/run.exit) == 0 ]]; then
  launcher="$(bash ma2110/pinned-producer-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
  ln -s "$launcher" "$tmp/producer-launcher"
else
  (cd ma2129/src; go test -c -o "$tmp/producer-launcher" .)
fi
cp ma2053/ma2053_test.go ma2063/ma2063_test.go ma2070/ma2070_test.go ma2078/ma2078_test.go ma2087/ma2087_test.go ma2095/ma2095_test.go ma2105/ma2105_test.go ma2106/ma2106_test.go ma2113/ma2113_test.go ma2117/ma2117_test.go ma2123/ma2123_test.go ma2127/ma2127_test.go ma2129/src/
cp lr651/src/lr651{,_match}_test.go ma2129/src/
export LR631_CORPUS="$PWD/lr621/corpus"
gofmt -w ma2129/src/{ma2053,ma2063,ma2070,ma2078,ma2087,ma2095,ma2105,ma2106,ma2113,ma2117,ma2123,ma2127}_test.go
cp ma2053/raw/baseline.log ma2129/raw/baseline.log
test "$(sha256sum ma2129/raw/baseline.log | cut -d' ' -f1)" = 8d89329cd3362eaee480705ae99fc11b3965536a6dea1b3559ff6b26019f7ac6
for p in ma2067 ma2070 ma2078 ma2089 ma2095 ma2105 ma2106 ma2113 ma2117 ma2123 ma2127;do python3 "$p/generate.py" ma2129/src/zeros3.go;done
rm -f ma2129/src/zeros3_df42_test.go
sed -e 's/off: make(\[\]int64, 1)/off: make([]uint32, 1)/g' -e 's/off: \[\]int64{0}/off: []uint32{0}/g' "$base/zeros3_df42_test.go" >ma2129/src/zeros3_df42_test.go
gofmt -w ma2129/src/zeros3.go
cp ma2129/src/zeros3.go "$tmp/unstamped.go"
(cd ma2129/src;ZEROS3_PRODUCER_UPDATE=1 "$tmp/producer-launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2129/raw/producer.log 2>&1
rm -f "$tmp/producer-launcher"
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2129/src/zeros3.go) <(normalize "$tmp/unstamped.go")
# The generating encoder is itself a producer. Only O/P closure hashes may change.
python3 - "$base/zeros3.go" ma2129/src/zeros3.go <<'CHECK'
import re, sys
def stamps(path):
 s=open(path).read().split('// BEGIN rgProducerSums',1)[1].split('// END rgProducerSums',1)[0]
 return dict(re.findall(r"([A-Z])[^a-zA-Z0-9\n]*([a-f0-9]{64})",s))
old,new=map(stamps,sys.argv[1:])
assert old.keys()==new.keys() and set(old)>={'O','P'}
print('restamped producer kinds:', sorted(k for k in old if old[k]!=new[k]))
CHECK
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2129/src/zeros3.go || [[ $? == 1 ]]) > ma2129/df81-reader-sealed-journal-portfolio.patch
(diff -u --label a/zeros3_df42_test.go --label b/zeros3_df42_test.go "$base/zeros3_df42_test.go" ma2129/src/zeros3_df42_test.go || [[ $? == 1 ]]) >> ma2129/df81-reader-sealed-journal-portfolio.patch
cp "$base"/{zeros3.go,zeros3_df42_test.go} "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2129/df81-reader-sealed-journal-portfolio.patch
cmp "$tmp/zeros3.go" ma2129/src/zeros3.go
cmp "$tmp/zeros3_df42_test.go" ma2129/src/zeros3_df42_test.go
export LR631_CORPUS="$PWD/lr621/corpus"
cd ma2129/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2053_test.go ma2063_test.go ma2070_test.go ma2078_test.go ma2087_test.go ma2095_test.go ma2105_test.go ma2106_test.go ma2113_test.go ma2117_test.go ma2123_test.go ma2127_test.go zeros3_df42_test.go lr651{,_match}_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log env GOTMPDIR="$tmp" go test -short -v -run '^Test(MA2053ReleaseEnvelopeAndLayout|MA2063SignedReleaseLifecycle|MA2070DictionaryViewShape|MA2078NativeFrameBudget|MA2087OffsetWidthBoundaries|MA2095AuthorityPieceCapsAndIdentity|MA2105LazyPinWorkerExact|MA2106BoundedLazyHistories|MA2113SealedJ1Exact|MA2117ProducerStampedSourceExact|MA2123ShortSealWriterExact|MA2127SealVerificationOrder|DF40SealRoundTrip|DF40SealConcurrent|DF50ConcurrentPurge|DF42WindowedShared|DF45ProducerIdentity)$' -count=1 -timeout=140s
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" = 17
cmp <(grep 'MA2053 exact' ../raw/baseline.log) <(grep 'MA2053 exact' ../raw/focus.log)
run_phase race ../raw/race.log env GOTMPDIR="$tmp" go test -race -short -v -run '^Test(MA2063SignedReleaseLifecycle|MA2070DictionaryViewShape|MA2078NativeFrameBudget|MA2087OffsetWidthBoundaries|MA2095AuthorityPieceCapsAndIdentity|MA2105LazyPinWorkerExact|MA2106BoundedLazyHistories|MA2113SealedJ1Exact|MA2117ProducerStampedSourceExact|MA2123ShortSealWriterExact|MA2127SealVerificationOrder|DF40SealRoundTrip|DF40SealConcurrent|DF50ConcurrentPurge|DF42WindowedShared)$' -count=1 -timeout=220s
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 15
for a in amd64 arm64;do
 CGO_ENABLED=0 GOOS=linux GOARCH="$a" go build -o "$tmp/zeros3-$a" zeros3.go
 go version -m "$tmp/zeros3-$a" >"../raw/build-$a.log"
 sha256sum "$tmp/zeros3-$a" >>"../raw/build-$a.log"; rm "$tmp/zeros3-$a"
done
printf '0\n' >../run.exit
