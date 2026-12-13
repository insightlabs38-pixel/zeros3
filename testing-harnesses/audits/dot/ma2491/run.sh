#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2491/run.exit ] || exit 0
test "$(cat ma2473/run.exit)" = 0
test "$(cat ma2489/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2491/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2491/src/; done
rm -f ma2491/src/zeros3.go
cp "$base/zeros3.go" ma2491/src/
python3 ma2473/generate.py ma2491/src/zeros3.go
gofmt -w ma2491/src/zeros3.go
test "$(git hash-object ma2491/src/zeros3.go)" = "$(head -1 ma2473/raw/candidate.hashes)"
cp ma2491/ma2491_test.go ma2491/src/
python3 ma2491/install.py ma2491/src/zeros3.go
gofmt -w ma2491/src/zeros3.go
(cd ma2491/src; git hash-object zeros3.go; sha256sum zeros3.go) >ma2491/raw/candidate.hashes
(diff -u --label a/zeros3.go --label b/zeros3.go "$PWD/ma2473/src/zeros3.go" ma2491/src/zeros3.go || [[ $? == 1 ]]) >ma2491/df84-85-sync-large-exact-commit-rows.patch
cp "$PWD/ma2473/src/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2491/df84-85-sync-large-exact-commit-rows.patch
cmp "$tmp/zeros3.go" ma2491/src/zeros3.go
cd ma2491/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_test.go ma2491_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2491LargeSignedCommitExactEncoding|Replicate_SourceDescriptor_EmptyObjectEndToEnd|Replicate_DuplicateDigestReferencesTransferOnce|BulkReplicate_NewToNewUsesBulkAndCollapsesRequests|BulkRestore_UsesBulkAcrossServers)$' -count=1 -timeout=210s
test "$(grep -c '^--- PASS:' ../raw/focus.log)" = 5
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2491LargeSignedCommitExactEncoding|BulkReplicate_NewToNewUsesBulkAndCollapsesRequests)$' -count=1 -timeout=210s
test "$(grep -c '^--- PASS:' ../raw/race.log)" = 2
printf '0\n' >../run.exit
