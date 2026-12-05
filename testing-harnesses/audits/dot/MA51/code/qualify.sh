#!/bin/bash
set -euo pipefail
repo=${1:?local repo}
gitdir=$(git -C "$repo" rev-parse --absolute-git-dir)
git -C "$repo" cat-file -e dfbbc8b95a25814840a124df0b88be3d1ad44008:zeros3.go
cmp raw/native-stock.receipt raw/native-combined.receipt
(
 cd full
 GIT_DIR="$gitdir" ZEROS3_CAS_BATCH_MIB=1 ../tmp/native-combined.test -test.v -test.timeout 8m -test.run '^(TestMA51NativeFrames|TestAuthorityClosure(NegotiatesVersionFeaturesAndDepth|SyncExport|SyncReplication|DiscardsStagedTailAfterFlush)|TestAuthority(NativeClosureTransferAndInterruption|ThinClosureUsesDestinationBasesAndFallsBack|RecoverPeerClosure))$'
 ZEROS3_CAS_BATCH_MIB=1 go test -race -count=1 -timeout 7m -run '^(TestMA51NativeFrames|TestAuthorityClosureDiscardsStagedTailAfterFlush|TestAuthorityThinClosureUsesDestinationBasesAndFallsBack)$'
 go build -trimpath -o ../tmp/ma51-engine zeros3.go
 sha256sum zeros3.go ../tmp/ma51-engine
)>raw/qualify.txt 2>&1
