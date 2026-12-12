#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
[ ! -f ma2135/run.exit ] || exit 0
exec 9>native-stage-0329.lock; flock -w 1800 9
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df80-81-4074ce8"
test "$(git hash-object "$base/zeros3.go")" = 35aa81b3156f777d4d929b35fd3ea93998caff60
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2135/src/; done
rm -f ma2135/src/{zeros3.go,ma2135_test.go}
cp "$base/zeros3.go" ma2135/src/
launcher="$(bash ma2110/pinned-producer-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
ln -s "$launcher" "$tmp/producer-launcher"
cp ma2053/ma2053_test.go ma2063/ma2063_test.go ma2135/ma2135_test.go ma2135/src/
cp lr651/src/lr651{,_match}_test.go ma2135/src/
export LR631_CORPUS="$PWD/lr621/corpus"
gofmt -w ma2135/src/{ma2053,ma2063,ma2135}_test.go
cp ma2053/raw/baseline.log ma2135/raw/baseline.log
test "$(sha256sum ma2135/raw/baseline.log | cut -d' ' -f1)" = 8d89329cd3362eaee480705ae99fc11b3965536a6dea1b3559ff6b26019f7ac6
python3 ma2135/generate.py ma2135/src/zeros3.go
gofmt -w ma2135/src/zeros3.go
cp ma2135/src/zeros3.go "$tmp/unstamped.go"
(cd ma2135/src;ZEROS3_PRODUCER_UPDATE=1 "$tmp/producer-launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2135/raw/producer.log 2>&1
rm -f "$tmp/producer-launcher"
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2135/src/zeros3.go) <(normalize "$tmp/unstamped.go")
# The generating encoder is itself a producer. Only O/P closure hashes may change.
python3 - "$base/zeros3.go" ma2135/src/zeros3.go <<'CHECK'
import re, sys
def stamps(path):
 s=open(path).read().split('// BEGIN rgProducerSums',1)[1].split('// END rgProducerSums',1)[0]
 return dict(re.findall(r"([A-Z])[^a-zA-Z0-9\n]*([a-f0-9]{64})",s))
old,new=map(stamps,sys.argv[1:])
assert old.keys()==new.keys() and set(old)>={'O','P'}
print('restamped producer kinds:', sorted(k for k in old if old[k]!=new[k]))
CHECK
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2135/src/zeros3.go || [[ $? == 1 ]]) > ma2135/df81-grouped-authority-suffix-refresh.patch
cp "$base/zeros3.go" "$tmp/zeros3.go"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2135/df81-grouped-authority-suffix-refresh.patch
cmp "$tmp/zeros3.go" ma2135/src/zeros3.go
export LR631_CORPUS="$PWD/lr621/corpus"
cd ma2135/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2053_test.go ma2063_test.go ma2135_test.go lr651{,_match}_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log env GOTMPDIR="$tmp" go test -short -v -run '^Test(MA2053ReleaseEnvelopeAndLayout|MA2063SignedReleaseLifecycle|MA2135AuthorityTailAcrossRealGroupRollover|B9GroupedLifecycle|B9MixedLegacyAndGrouped|B9ConcurrentGrouped|DF45ProducerIdentity)$' -count=1 -timeout=140s
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" = 7
cmp <(grep 'MA2053 exact' ../raw/baseline.log) <(grep 'MA2053 exact' ../raw/focus.log)
run_phase race ../raw/race.log env GOTMPDIR="$tmp" go test -race -short -v -run '^Test(MA2063SignedReleaseLifecycle|MA2135AuthorityTailAcrossRealGroupRollover|B9GroupedLifecycle|B9MixedLegacyAndGrouped|B9ConcurrentGrouped)$' -count=1 -timeout=130s
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 5
for a in amd64 arm64;do
 CGO_ENABLED=0 GOOS=linux GOARCH="$a" go build -o "$tmp/zeros3-$a" zeros3.go
 go version -m "$tmp/zeros3-$a" >"../raw/build-$a.log"
 sha256sum "$tmp/zeros3-$a" >>"../raw/build-$a.log"; rm "$tmp/zeros3-$a"
done
printf '0\n' >../run.exit
