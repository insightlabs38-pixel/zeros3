#!/bin/bash
set -euo pipefail
repo=${1:?repo}
gitdir=$(git -C "$repo" rev-parse --absolute-git-dir)
cmp variants/combined/zeros3.go full/zeros3.go
cmp raw/native-stock-1.receipt raw/native-combined-1.receipt
(
 cd full
 GIT_DIR="$gitdir" ZEROS3_CAS_BATCH_MIB=1 ../tmp/native-combined.test -test.v -test.timeout 10m -test.run '^(TestMA52NativePeerRecovery|TestDF5(ScopedCompiledRepair|MetadataLastControl|DiscoveryMatchesBruteClosure|ScopedStreamRefusesInvalidBody|ScopedMultiBaseSnapshot)|TestAuthority(RepairPaths|ObjectRepairPreservesRecordUntilExactReplacement|RecoverPeerWithExactCDCFallback))$'
 ZEROS3_CAS_BATCH_MIB=1 go test -race -count=1 -timeout 10m -run '^(TestMA52NativePeerRecovery|TestDF5DiscoveryMatchesBruteClosure|TestDF5ScopedStreamRefusesInvalidBody)$'
 go build -trimpath -o ../tmp/ma52-engine zeros3.go
 sha256sum zeros3.go ../tmp/ma52-engine
)>raw/qualify.txt 2>&1
