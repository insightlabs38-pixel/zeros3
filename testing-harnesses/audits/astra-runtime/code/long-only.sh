#!/bin/bash
# Produce a standalone diff against the original pin on stdout.
# Only the source map depends on 0001 and 0002. Rebuild it in scratch.
set -euo pipefail
pin=f668c49236441474132e17cf0bc7d65d3a42db9d
case ${1:-cache} in
 cache)
   patches=(0003-long-trial)
   testfile=zeros3_astra_long_test.go
   rev=813462c5acc50cb309bf7b189c9ed2a19d4a4713
   map=-152,14
   region='/^func longKey(/,/^func (r \*longHit) close()/p'
   ;;
 reuse|fit|loans)
   patches=(0005-reuse-reconstruction)
   testfile=zeros3_astra_buffers_test.go
   rev=097ed91064ca2b9af724e43486af856294fbcdd3
   if [[ $1 == fit || $1 == loans ]]; then
     patches+=(0006-fit-output)
     rev=a55d799778eba29b7ad9eeb25ac5adffa420f05c
   fi
   if [[ $1 == loans ]]; then
     patches+=(0007-charge-loans)
     rev=2438b2b8b40ffafbb48aacfe532617f24236b640
   fi
   map=-145,21
   region='/^func authLongIdle(/,/^func (s \*Store) authOpenReader(/p'
   ;;
 *) exit 2 ;;
esac
base=$PWD
scratch=$(mktemp -d "${TMPDIR:?}/long-only.XXXXXX")
export GIT_DIR=$(git rev-parse --absolute-git-dir)
export GIT_WORK_TREE=$scratch GIT_INDEX_FILE=$scratch/index
cd "$scratch"
git read-tree "$pin"
for patch in "${patches[@]}"; do
  gzip -dc "$base/testing-harnesses/audits/astra-runtime/patches/$patch.patch.gz" > full.patch
  grep -Fx 'From: insightlabs38-pixel <insightlabs38@gmail.com>' full.patch >&2
  awk -v map="$map" '/^@@ / {omit=($2==map)} !omit {print}' full.patch > body.patch
  git apply --cached body.patch
done
git checkout-index -- zeros3.go $testfile
python3 "$base/testing-harnesses/deep-frontier/DF98/code/srcmap.py" "$pin"
git add -- zeros3.go
[[ $(git rev-parse :$testfile) == $(git rev-parse "$rev:$testfile") ]]
git show "$rev:zeros3.go" > combined
for file in combined zeros3.go; do
 sed -n "$region" "$file" > "$file.body"
done
test -s combined.body
cmp combined.body zeros3.go.body
git diff --cached --check "$pin"
git diff --cached --full-index "$pin" -- zeros3.go $testfile > change
git read-tree "$pin"
git apply --cached --check change
git apply --cached change
git ls-files --stage zeros3.go $testfile >&2
cat change
