#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
bash ma2884/upstream-overlay.sh
test "$(git hash-object ma2884/upstream/zeros3.go)" = 95cb6df0d13e450dc925e13f1a1676e4a137261c
mkdir -p ma2967/{upstream,raw}
stage="$(mktemp -d ma2967/overlay.XXXXXX)"
trap 'rm -rf -- "$stage"' EXIT
cp ma2884/upstream/zeros3.go "$stage/zeros3.go"
gzip -cd ma2967/upstream-root.patch.gz | (cd "$stage";patch --batch --fuzz=0 -p1) >ma2967/raw/upstream-apply.log
while read -r sha f; do
 if [[ ! "$f" =~ ^zeros3([_.[:alnum:]]*)\.go$ ]];then exit 12;fi
 test "$(git hash-object "$stage/$f")" = "$sha"
 if [[ -e ma2967/upstream/$f ]]; then
  cmp "$stage/$f" "ma2967/upstream/$f"
 else
  mv "$stage/$f" "ma2967/upstream/$f"
 fi
done <ma2967/upstream-root.git-blobs
printf 'Exact DF92/93 root overlay: %d modified/added root Go files matched GitHub blob IDs.\n' "$(wc -l <ma2967/upstream-root.git-blobs)" >ma2967/raw/upstream-proof.txt
