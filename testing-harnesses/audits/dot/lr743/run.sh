#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f lr743/run.exit ]||exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/lr743/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" LR743_CORPUS="$PWD/lr735/fixture"
. ./run-tools/run_phase.sh
sha256sum -c lr743/fixtures.sha256
test "$(git hash-object ma2508/tmp/base/zeros3.go)" = 537af41e4a1f5121cfc9756e4c127202643f7f05
for f in "$PWD"/ma2508/tmp/base/{go.mod,*_test.go};do ln -sf "$f" lr743/src/;done
rm -f lr743/src/zeros3.go
cp ma2508/tmp/base/zeros3.go lr743/src/zeros3.go
cp lr743/lr743_test.go lr743/src/
gofmt -w lr743/src/lr743_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json lr743/src/lr743_test.go lr743/fixtures.sha256);$GOMAXPROCS"
(cd lr743/src;run_phase native ../raw/native.log go test -short -v -run '^TestLR743WidthVsControlDelay$' -count=1 -timeout=160s)
test "$(grep -c 'LR743 release=' lr743/raw/native.log)" = 24
printf '0\n' >lr743/run.exit
