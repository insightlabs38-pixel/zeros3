#!/bin/bash
# Run from the repo root. Apply to a private index and check exact source parity with this checkout.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
dir=$(mktemp -d "${TMPDIR:?}/series.XXXXXX")
export GIT_INDEX_FILE=$dir/index
git read-tree f668c49236441474132e17cf0bc7d65d3a42db9d
for p in "$D"/patches/*.patch.gz; do
 gzip -dc "$p" > "$dir/patch"
 grep -Fx 'From: insightlabs38-pixel <insightlabs38@gmail.com>' "$dir/patch"
 git apply --cached --check "$dir/patch"
 git apply --cached "$dir/patch"
 echo "$p"
done
git diff --cached --exit-code HEAD -- zeros3.go zeros3_astra_test.go zeros3_astra_long_test.go zeros3_astra_buffers_test.go zeros3_astra_serial_test.go zeros3_astra_frames_test.go zeros3_astra_inflate_test.go zeros3_astra_interior_test.go zeros3_astra_budget_test.go zeros3_astra_edge_test.go zeros3_astra_literal_test.go zeros3_astra_run_test.go zeros3_astra_direct_test.go zeros3_astra_credit_test.go zeros3_astra_interest_test.go zeros3_astra_project_test.go zeros3_astra_attach_test.go zeros3_astra_inherit_test.go zeros3_astra_splice_test.go zeros3_astra_pages_test.go zeros3_p2_read_test.go testing-harnesses/z4/t1/costs-normal{,.meta}.json
git ls-files --stage zeros3.go zeros3_astra_test.go zeros3_astra_long_test.go zeros3_astra_buffers_test.go zeros3_astra_serial_test.go zeros3_astra_frames_test.go zeros3_astra_inflate_test.go zeros3_astra_interior_test.go zeros3_astra_budget_test.go zeros3_astra_edge_test.go zeros3_astra_literal_test.go zeros3_astra_run_test.go zeros3_astra_direct_test.go zeros3_astra_credit_test.go zeros3_astra_interest_test.go zeros3_astra_project_test.go zeros3_astra_attach_test.go zeros3_astra_inherit_test.go zeros3_astra_splice_test.go zeros3_astra_pages_test.go zeros3_p2_read_test.go testing-harnesses/z4/t1/costs-normal{,.meta}.json
