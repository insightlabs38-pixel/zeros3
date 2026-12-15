#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3434/run.exit)" = 0
runtime='TestMA3439ExactRank|TestAuthoritySimilarity(IndexedCandidatesScopeAndFallback|HotPostingsRetainOlderScopedBase|UsesScopedAliasForIndexedDiscovery|OneTargetUsesPriorGeneration)|TestAuthorityPlannerReusesPlansAndReverts|TestAuthorityPlanCacheNeverHidesPhysicalCorruption'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=7 bash run-tools/qualify-df103.sh ma3439 optimizer-exact-small-shortlist "^($runtime|TestDF45ProducerIdentity)$" 8 1
