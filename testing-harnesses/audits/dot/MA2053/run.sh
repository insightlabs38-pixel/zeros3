#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2053/run.exit ] || exit 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df80-81-4074ce8"
test "$(git hash-object "$base/zeros3.go")" = 35aa81b3156f777d4d929b35fd3ea93998caff60
if [[ ${MA2053_RESUME_STAMPED:-0} != 1 ]]; then
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2053/src/; done
rm -f ma2053/src/{zeros3.go,ma2053_test.go}
cp "$base/zeros3.go" ma2053/src/
(cd ma2053/src; go test -c -o "$tmp/producer-launcher" .)
cp ma2053/ma2053_test.go ma2053/src/
cp lr651/src/lr651{,_match}_test.go ma2053/src/
export LR631_CORPUS="$PWD/lr621/corpus"
gofmt -w ma2053/src/ma2053_test.go
(cd ma2053/src; go test -short -v -run '^TestMA2053ReleaseEnvelopeAndLayout$' -count=1 -timeout=160s) > ma2053/raw/baseline.log 2>&1
python3 ma2053/generate.py ma2053/src/zeros3.go
gofmt -w ma2053/src/zeros3.go
cp ma2053/src/zeros3.go "$tmp/unstamped.go"
(cd ma2053/src;ZEROS3_PRODUCER_UPDATE=1 "$tmp/producer-launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2053/raw/producer.log 2>&1
rm -f "$tmp/producer-launcher"
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2053/src/zeros3.go) <(normalize "$tmp/unstamped.go")
# The generating encoder is itself a producer. Only O/P closure hashes may change.
python3 - "$base/zeros3.go" ma2053/src/zeros3.go <<'CHECK'
import re, sys
def stamps(path):
 s=open(path).read().split('// BEGIN rgProducerSums',1)[1].split('// END rgProducerSums',1)[0]
 return dict(re.findall(r"([A-Z])[^a-zA-Z0-9\n]*([a-f0-9]{64})",s))
old,new=map(stamps,sys.argv[1:])
assert old.keys()==new.keys() and set(old)>={'O','P'}
assert {k for k in old if old[k]!=new[k]}=={'O','P'} and new['O']==new['P']
CHECK
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2053/src/zeros3.go || [[ $? == 1 ]]) > ma2053/df81-exact-frame-bookkeeping.patch
cp "$base/zeros3.go" "$tmp/zeros3.go"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2053/df81-exact-frame-bookkeeping.patch
cmp "$tmp/zeros3.go" ma2053/src/zeros3.go
else
 test "$(git hash-object ma2053/src/zeros3.go)" = "${MA2053_STAMPED_BLOB:?}"
 test "$(grep -c 'MA2053 exact' ma2053/raw/baseline.log)" = 144
 grep -q '^--- PASS: TestDF45ProducerIdentity' ma2053/raw/producer.log
 (diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2053/src/zeros3.go || [[ $? == 1 ]]) > ma2053/df81-exact-frame-bookkeeping.patch
 cp "$base/zeros3.go" "$tmp/zeros3.go"
 patch --batch --fuzz=0 -d "$tmp" -p1 <ma2053/df81-exact-frame-bookkeeping.patch
 cmp "$tmp/zeros3.go" ma2053/src/zeros3.go
fi
export LR631_CORPUS="$PWD/lr621/corpus"
cd ma2053/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2053_test.go lr651{,_match}_test.go);$GOMAXPROCS"
sel='^Test(MA2053ReleaseEnvelopeAndLayout|DF81LayoutCopiesMatchDecode|DF81LeanPayloadAgainstFull|DF81LeanDeterministic|DF16DefaultEnvelopeUnchanged|DF16PrimedRoundTrip|DF16FramingEquivalence|DF29LZRCFrameRoundTrip|DF45ProducerIdentity)$'
if [[ ${MA2053_RACE_RESUME:-0} == 1 ]]; then
 test "$(git hash-object zeros3.go)" = ea18d054a80efd87d54ca1696aa1ecacad107056
 test "$(git hash-object ma2053_test.go)" = be89dd15543dec8f6a32e66720611fa769c42f31
 read -r _ digest < ../raw/focus.log.focus.sha256
 test "$(sha256sum ../raw/focus.log | cut -d' ' -f1)" = "$digest"
else
run_phase focus ../raw/focus.log env GOTMPDIR="$tmp" go test -short -v -run "$sel" -count=1 -timeout=170s
fi
test "$(grep -c 'MA2053 exact' ../raw/focus.log)" = 144
diff -u <(grep 'MA2053 exact' ../raw/baseline.log) <(grep 'MA2053 exact' ../raw/focus.log)
if [[ ${MA2053_RACE_RESUME:-0} == 1 ]]; then
 test "$(sha256sum ../raw/race-partial-timeout.log | cut -d' ' -f1)" = 49a08f06e8d42fd5b40096506d02a81bac6a3d6ae97294a9d8f9a8783c798581
 for name in MA2053ReleaseEnvelopeAndLayout DF16DefaultEnvelopeUnchanged DF16PrimedRoundTrip DF29LZRCFrameRoundTrip DF81LayoutCopiesMatchDecode;do
  grep -q "^--- PASS: Test$name " ../raw/race-partial-timeout.log
 done
 if grep -Eq 'WARNING: DATA RACE|^--- FAIL:' ../raw/race-partial-timeout.log;then exit 1;fi
 run_phase race-rest ../raw/race-rest.log env GOTMPDIR="$tmp" go test -race -short -v -run '^TestDF81(LeanPayloadAgainstFull|LeanDeterministic)$' -count=1 -timeout=110s
 test "$(grep -c '^--- PASS: Test' ../raw/race-rest.log)" = 2
else
run_phase race ../raw/race.log env GOTMPDIR="$tmp" go test -race -short -v -run "${sel/|DF45ProducerIdentity/}" -count=1 -timeout=220s
fi
for a in amd64 arm64;do
 CGO_ENABLED=0 GOOS=linux GOARCH="$a" go build -o "$tmp/zeros3-$a" zeros3.go
 go version -m "$tmp/zeros3-$a" >"../raw/build-$a.log"
 sha256sum "$tmp/zeros3-$a" >>"../raw/build-$a.log"; rm "$tmp/zeros3-$a"
done
printf '0\n' >../run.exit
