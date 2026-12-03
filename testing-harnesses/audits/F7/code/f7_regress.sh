#!/bin/sh
# usage: f7_regress.sh <test-binary> <dir> <out>
re='^(TestAuthorityCrashMatrix|TestAuthorityClosureNegotiatesVersionFeaturesAndDepth|TestAuthorityNativeClosureTransferAndInterruption|TestAuthorityZN7ModelHistory|TestAuthorityZN7BaseRetentionRevertAndFeature|TestAuthorityZN7QuantizedDerivationKeepsSourceAndImatrixAlive|TestAuthorityHardCodecsFeatureLifecycle|TestAuthorityStreamAndIQ3FeaturesRefuseOlderBuilds|TestZstdReachIsAStoreFeature|TestAuthorityFeatureUpgradeMarksReach|TestB5FeatureGate|TestDF16FeatureFence|TestDF16NativePrimedLifecycle|TestDF16TransferTierRepair|TestDF25.*|TestDF24.*|TestDF23NativeFeatureGate|TestF7FeatureFloorTransientRead)$'
cd "$2" && start=$(date -u +%FT%TZ) && timeout 2400 "$1" -test.run "$re" -test.v -test.timeout 2400s > "$3.log" 2>&1; rc=$?
{ echo "binary=$1 dir=$2 head=$(git -C "$2" rev-parse HEAD) start=$start end=$(date -u +%FT%TZ) exit=$rc"; grep -E '^(--- |ok|FAIL|PASS)' "$3.log"; } > "$3"
