#!/bin/bash
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
dir=$(mktemp -d "${TMPDIR:?}/alt.XXXXXX")
export GIT_INDEX_FILE=$dir/index
rev=47765b99e4213774d7bce890e7b4245b2c8d1dab
git read-tree "$rev^"
gzip -dc "$D/patches/alternatives/I-handoff.patch.gz" > "$dir/patch"
grep -Fx 'From: insightlabs38-pixel <insightlabs38@gmail.com>' "$dir/patch"
git apply --cached --check "$dir/patch"
git apply --cached "$dir/patch"
git diff --cached --exit-code "$rev" -- zeros3.go zeros3_astra_test.go
git ls-files --stage zeros3.go zeros3_astra_test.go
