#!/bin/bash
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
dir=$(mktemp -d "${TMPDIR:?}/alt.XXXXXX")
export GIT_INDEX_FILE=$dir/index
case ${1:-I} in
 I) patch=I-handoff; testfile=zeros3_astra_test.go; rev=47765b99e4213774d7bce890e7b4245b2c8d1dab ;;
 O) patch=O-helpers; testfile=zeros3_astra_helpers_test.go; rev=b6a7ffdfb50e16bbd6aa2c570a41629f9ac3cc8d ;;
 *) exit 2 ;;
esac
git read-tree "$rev^"
gzip -dc "$D/patches/alternatives/$patch.patch.gz" > "$dir/patch"
grep -Fx 'From: insightlabs38-pixel <insightlabs38@gmail.com>' "$dir/patch"
git apply --cached --check "$dir/patch"
git apply --cached "$dir/patch"
git diff --cached --exit-code "$rev" -- zeros3.go "$testfile"
git ls-files --stage zeros3.go "$testfile"
