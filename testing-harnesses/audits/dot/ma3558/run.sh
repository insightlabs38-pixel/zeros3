#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
runtime='Test(MA2410PartPagePreservesOrder|MA2411ExactCursorFilter|MA3558CurrentOwnerMethodCosts|ListParts_Pagination(_InvalidQueryValues|_RestartThenPaginate|_OverwrittenPartNoDuplicate)?|ListMultipartUploads_Pagination_(Matrix|RestartStableOrdering|SameKeyMultipleUploadIDs_PageSplit|CommonPrefixBoundary|CompletedAndAbortedAreAbsent)|ListMultipartUploads_Delimiter_MultiCharacter|ListMultipartUploads_Scale_1200Traversal)'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=14 MA3558_RACE=1 bash run-tools/qualify-df103.sh ma3558 bounded-multipart-pages "^($runtime|TestDF45ProducerIdentity)$" 15 1
