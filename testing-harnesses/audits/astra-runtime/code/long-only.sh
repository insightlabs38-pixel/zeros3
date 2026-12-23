#!/bin/bash
# Produce a standalone diff against the original pin on stdout.
# Only the source map depends on 0001 and 0002. Rebuild it in scratch.
set -euo pipefail
pin=f668c49236441474132e17cf0bc7d65d3a42db9d
base=$PWD
scratch=$(mktemp -d "${TMPDIR:?}/long-only.XXXXXX")
export GIT_DIR=$(git rev-parse --absolute-git-dir)
export GIT_WORK_TREE=$scratch GIT_INDEX_FILE=$scratch/index
cd "$scratch"
git read-tree "$pin"
gzip -dc "$base/testing-harnesses/audits/astra-runtime/patches/0003-long-trial.patch.gz" > full.patch
grep -Fx 'From: insightlabs38-pixel <insightlabs38@gmail.com>' full.patch >&2
awk '/^@@ / {omit=($2=="-152,14")} !omit {print}' full.patch > body.patch
git apply --cached body.patch
git checkout-index -- zeros3.go zeros3_astra_long_test.go
python3 "$base/testing-harnesses/deep-frontier/DF98/code/srcmap.py" "$pin"
git add -- zeros3.go
[[ $(git rev-parse :zeros3_astra_long_test.go) == 9ddb114416a7c7ccb52aa943106938ef5c059556 ]]
git show 813462c5acc50cb309bf7b189c9ed2a19d4a4713:zeros3.go > combined
for file in combined zeros3.go; do
 sed -n '/^func longKey(/,/^func (r \*longHit) close()/p' "$file" > "$file.body"
done
test -s combined.body
cmp combined.body zeros3.go.body
git diff --cached --check "$pin"
git diff --cached --full-index "$pin" -- zeros3.go zeros3_astra_long_test.go > change
git read-tree "$pin"
git apply --cached --check change
git apply --cached change
git ls-files --stage zeros3.go zeros3_astra_long_test.go >&2
cat change
