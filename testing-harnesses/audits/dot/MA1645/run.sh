#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1200 9
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma1645/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
base="$PWD/recovery-df7778"; test "$(git hash-object "$base/zeros3.go")" = 4eda202b6796f965c3d532772ecff10648ae3a61
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma1645/src/; done
cp "$base/zeros3.go" ma1645/src/
cp ma1645/ma1645_test.go ma1645/src/
python3 ma1645/generate.py ma1645/src/zeros3.go
gofmt -w ma1645/src/zeros3.go
cp ma1645/src/zeros3.go ma1645/tmp/before.go
(cd ma1645/src;ZEROS3_PRODUCER_UPDATE=1 ../../ma1634/tmp/launcher.test -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma1645/raw/producer.log 2>&1
normalize() { sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$1"; }
cmp <(normalize ma1645/src/zeros3.go) <(normalize ma1645/tmp/before.go)
cmp <(sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$base/zeros3.go") <(sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' ma1645/src/zeros3.go)
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1645/src/zeros3.go >ma1645/df78-retire-prefix-on-abort.patch || test "$?" = 1
cp "$base/zeros3.go" "$tmp/zeros3.go"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma1645/df78-retire-prefix-on-abort.patch >ma1645/raw/zero-fuzz.log
cmp "$tmp/zeros3.go" ma1645/src/zeros3.go
cd ma1645/src
sel='^Test(MA1645SignedAbortReopen|DF78Prefix|DF78PrefixRaces|DF45ProducerIdentity)$'
go test -short -v -run "$sel" -count=1 -timeout=150s >../raw/focused.log 2>&1
test "$(grep -c '^--- PASS: Test' ../raw/focused.log)" = 4
go test -race -short -v -run "${sel/|DF45ProducerIdentity/}" -count=1 -timeout=150s >../raw/race.log 2>&1
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 3
for a in amd64 arm64;do
 CGO_ENABLED=0 GOOS=linux GOARCH="$a" go build -o "../tmp/zeros3-$a" zeros3.go
 go version -m "../tmp/zeros3-$a" >"../raw/build-$a.log"
 sha256sum "../tmp/zeros3-$a" >>"../raw/build-$a.log"
 rm "../tmp/zeros3-$a"
done
printf '0\n' >../run.exit
