#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3450/run.exit)" = 0
runtime='TestMA3454ExactRank|TestAuthoritySimilarity(IndexedCandidatesScopeAndFallback|HotPostingsRetainOlderScopedBase|UsesScopedAliasForIndexedDiscovery|OneTargetUsesPriorGeneration)|TestAuthorityPlanner(ReusesPlansAndReverts|RepGroupsExact)|TestAuthorityPlanCacheNeverHidesPhysicalCorruption'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=8 bash run-tools/qualify-df103.sh ma3454 optimizer-exact-rank-posting-views "^($runtime|TestDF45ProducerIdentity)$" 9 1
