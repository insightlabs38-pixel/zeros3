#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3446/run.exit)" = 0
runtime='TestMA3449ExactRank|TestAuthoritySimilarity(IndexedCandidatesScopeAndFallback|HotPostingsRetainOlderScopedBase|UsesScopedAliasForIndexedDiscovery|OneTargetUsesPriorGeneration)|TestAuthorityPlanner(ReusesPlansAndReverts|RepGroupsExact)|TestAuthorityPlanCacheNeverHidesPhysicalCorruption'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=8 bash run-tools/qualify-df103.sh ma3449 optimizer-exact-rank-score-buffer "^($runtime|TestDF45ProducerIdentity)$" 9 1
