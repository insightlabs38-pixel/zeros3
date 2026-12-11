#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1200 9
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma1667/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
base="$PWD/recovery-df7778"; test "$(git hash-object "$base/zeros3.go")" = 4eda202b6796f965c3d532772ecff10648ae3a61
test "$(grep -c '^--- PASS: Test' ma1667/raw/focused.log)" = 15
test "$(grep -c '^PASS$' ma1667/raw/focused.log)" = 1
test "$(grep -c '^ok' ma1667/raw/focused.log)" = 1
cp "$base/zeros3.go" "$tmp/zeros3.go"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma1667/df7778-plain-list-reservation.patch >ma1667/raw/zero-fuzz-resumed.log
cmp "$tmp/zeros3.go" ma1667/src/zeros3.go
cd ma1667/src
sel='^Test(MA1667PlainFirstPageCapacity|DF68ListObjectsV2MatchesIncumbent|DF68ListObjectsV2ManifestError|DF77SuffixMatchesReplay|ListObjectsV2_.*|DF45ProducerIdentity)$'
test "$(grep -c '^--- PASS: Test' ../raw/focused.log)" = 15
go test -race -short -v -run "${sel/|DF45ProducerIdentity/}" -count=1 -timeout=150s >../raw/race.log 2>&1
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 14
for a in amd64 arm64;do
 CGO_ENABLED=0 GOOS=linux GOARCH="$a" go build -o "../tmp/zeros3-$a" zeros3.go
 go version -m "../tmp/zeros3-$a" >"../raw/build-$a.log"
 sha256sum "../tmp/zeros3-$a" >>"../raw/build-$a.log"
 rm "../tmp/zeros3-$a"
done
printf '0\n' >../run.exit
