#!/bin/bash
# usage: t17.sh <tree>   runs the 17 tests that failed in F25B's final suite, with go1.27.5
. /home/user/env127.sh
cd /home/user/$1 || exit 1
R='^(TestAuthorityOldBinaryRefusesAndLeavesStoreUntouched|TestAuthorityBundleExportToOldBinary|TestAuthorityClosureSyncReplication|TestAuthorityReplicationToNewAndOldDestinations|TestAuthorityRevertAllLowersFloorAndOldBinaryReopens|TestAuthorityHardCodecsFeatureLifecycle|TestAuthorityStreamAndIQ3FeaturesRefuseOlderBuilds|TestB10IncumbentNoWorse|TestB9OldBinaryRefuses|TestDF2CompactBasis|TestDF2CompactAuthorityEdges|TestDF40Compat|TestDF40PrefeatureBinaryManifests|TestDF52OldBuildRefuses|TestFB02_PeerResponsesAreBounded|TestGF7TranslatedAuthority|TestP4_PreP4BinaryUnderstandsDeferredStore)$'
echo "# tree=$1 commit=$(git rev-parse HEAD) zeros3.go=$(sha256sum zeros3.go|cut -d' ' -f1) $(go version) $(date -u +%FT%TZ)"
go test -count=1 -v -timeout 60m -run "$R" . 2>&1
echo "# exit=$? $(date -u +%FT%TZ)"
