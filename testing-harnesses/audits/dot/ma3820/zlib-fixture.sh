#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
d="$PWD/tmp";mkdir -p "$d"
if [[ -s "$d/receipt.sha256" && -s "$d/ofs.sha256" ]];then
 (cd "$d"; sha256sum -c receipt.sha256; sha256sum -c ofs.sha256)
 exit 0
fi
s=$(mktemp -d "$d/zlib-git.XXXXXX")
trap 'rm -rf -- "$s"' EXIT
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
git init -q --object-format=sha1 "$s"
mkdir "$s/hooks"
git -C "$s" config core.hooksPath "$s/hooks"
git -C "$s" config user.name "Fixture generator"
git -C "$s" config user.email "fixture@example.invalid"
git -C "$s" config core.autocrlf false
git -C "$s" config commit.gpgsign false
if [[ -s "$d/input-blobs.pack" ]];then
 git -C "$s" index-pack --strict --stdin <"$d/input-blobs.pack" >/dev/null
fi
tags=(v1.2.13 v1.3 v1.3.1)
for i in "${!tags[@]}";do
 t="${tags[i]}"
 while read -r tag rev path sha size;do
  [[ "$tag" == "$t" ]] || continue
  if ! git -C "$s" cat-file blob "$sha" >"$s/$path" 2>/dev/null;then
  curl -fsSL --max-time 20 "https://raw.githubusercontent.com/madler/zlib/$rev/$path" -o "$s/$path"
  fi
  [[ "$(git hash-object "$s/$path")" == "$sha" && "$(wc -c <"$s/$path")" == "$size" ]]
  git -C "$s" add "$path"
 done <zlib-blobs.txt
 z="2000-01-0$((i+1))T00:00:00Z"
 GIT_AUTHOR_DATE="$z" GIT_COMMITTER_DATE="$z" git -C "$s" commit -q -m "zlib fixture $t"
done
git -C "$s" rev-list --objects --no-object-names HEAD |sort -u >"$d/ids"
for name in default ofs full;do
 p=(--window=24 --depth=16 --threads=1)
 if [[ "$name" == ofs ]];then p+=(--delta-base-offset);fi
 if [[ "$name" == full ]];then p=(--window=0 --depth=16 --threads=1);fi
 printf 'HEAD\n'|git -C "$s" pack-objects --stdout --revs --no-reuse-object --no-reuse-delta "${p[@]}" >"$d/$name.pack"
 git -C "$s" index-pack --strict --stdin <"$d/$name.pack" >/dev/null
done
(cd "$d"; sha256sum default.pack full.pack ids ../zlib-blobs.txt >receipt.sha256; sha256sum ofs.pack >ofs.sha256)
