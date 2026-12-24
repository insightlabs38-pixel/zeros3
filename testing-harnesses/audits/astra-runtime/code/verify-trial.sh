#!/bin/bash
# Check a trial patch with the exact engine and test used in the benchmark.
# Run from the repository root. With a second argument, export just those
# two files to an empty scratch directory for an overlay build.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
tmp=$(mktemp -d "${TMPDIR:?}/trial.XXXXXX")
export GIT_INDEX_FILE=$tmp/index
case "$1" in
 W) patch=W-history; name=ghost; stamp=w; base=a01035700db418403e37bb943ac8881dd43ffffc ;;
 AA) patch=AA-serial; name=serialbatch; stamp=aa; base=a44cfbfad77c7741f902d969c16b5944b84092ab ;;
 R) patch=R-batch; name=response; stamp=r; base=a44cfbfad77c7741f902d969c16b5944b84092ab ;;
 *) exit 2 ;;
esac
git read-tree "$base"
gzip -dc "$D/patches/alternatives/$patch.patch.gz" > "$tmp/patch"
grep -Fx 'From: insightlabs38-pixel <insightlabs38@gmail.com>' "$tmp/patch"
git apply --cached --check "$tmp/patch"
git apply --cached "$tmp/patch"
file=zeros3_astra_${name}_test.go
diff -u <(head -2 "$D/raw/$stamp-build.txt") <(git rev-parse :zeros3.go ":$file")
git ls-files --stage zeros3.go "$file"
if [[ $# == 2 ]];then
  mkdir -p "$2"
  git checkout-index --prefix="$(realpath "$2")/" -- zeros3.go "$file"
fi
