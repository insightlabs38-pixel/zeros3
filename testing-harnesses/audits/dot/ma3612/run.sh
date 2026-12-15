#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3600/run.exit)" = 0
runtime='TestMA3612SignedEncodingXML|TestDF68(XMLTextMatchesEncodingXML|ISO8601|ResponseTypesMatchEncodingXML)|TestListMultipartUploads_(Delimiter_UnicodeAndRepeatedSlashes|Pagination_RestartStableOrdering)|TestListParts_Pagination_(OverwrittenPartNoDuplicate|RestartThenPaginate)'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=8 bash run-tools/qualify-df103.sh ma3612 bounded-page-snapshot-xml "^($runtime|TestDF45ProducerIdentity)$" 9 1
