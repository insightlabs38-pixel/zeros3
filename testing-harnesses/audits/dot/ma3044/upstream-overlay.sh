#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"
bash ma2967/upstream-overlay.sh
mkdir -p ma3044/upstream
for f in zeros3.go zeros3_df94_test.go;do
 if [[ -f "ma3044/upstream/$f" ]] && [[ "$(git hash-object "ma3044/upstream/$f")" == "$(awk -v x="$f" '$2==x{print $1}' ma3044/upstream-root.git-blobs)" ]];then continue;fi
 target="$(mktemp "$r/ma3044/upstream/.scratch.XXXXXX")"
 if [[ -f "ma2967/upstream/$f" ]];then cp "ma2967/upstream/$f" "$target";else rm "$target";fi
 patch --fuzz=0 --batch "$target" <"ma3044/source/$f.udiff"
 expected="$(awk -v x="$f" '$2==x{print $1}' ma3044/upstream-root.git-blobs)"
 test -n "$expected" && test "$(git hash-object "$target")" = "$expected"
 mv "$target" "ma3044/upstream/$f"
done
while read -r h p;do test "$(git hash-object "ma3044/upstream/$p")" = "$h";done <ma3044/upstream-root.git-blobs
