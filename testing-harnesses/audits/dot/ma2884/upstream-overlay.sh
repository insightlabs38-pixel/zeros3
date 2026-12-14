#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(git hash-object ma2667/stage/baseline.go)" = fdb3c553890488ad1c9da2f38c94a96513e60944
mkdir -p ma2884/{upstream,raw}
stage="$(mktemp -d ma2884/overlay.XXXXXX)"
trap 'rm -rf -- "$stage"' EXIT
while read -r sha f;do
 if [[ ! "$f" =~ ^zeros3([_.[:alnum:]]*)\.go$ ]];then exit 12;fi
 if [[ -f ma2729/src/$f ]];then cp -L "ma2729/src/$f" "$stage/$f";fi
done <ma2884/upstream-root.git-blobs
gzip -cd ma2884/upstream-root.patch.gz | (cd "$stage";patch --batch --fuzz=0 -p1) >ma2884/raw/upstream-apply.log
while read -r sha f;do
 test "$(git hash-object "$stage/$f")" = "$sha" || exit 14
 if [[ -e ma2884/upstream/$f ]];then
  cmp "$stage/$f" "ma2884/upstream/$f"
 else
  mv "$stage/$f" "ma2884/upstream/$f"
 fi
done <ma2884/upstream-root.git-blobs
printf 'Exact read-only DF91 root overlay: %d files matched GitHub blob IDs.\n' "$(wc -l <ma2884/upstream-root.git-blobs)" >ma2884/raw/upstream-proof.txt
