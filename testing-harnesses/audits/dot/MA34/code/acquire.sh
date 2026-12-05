#!/usr/bin/env bash
set -euo pipefail
dest=$1
mkdir -p "$dest"
while read -r f u h;do
  if [[ ! -f "$dest/$f" ]];then
    curl -q -fLsS --max-time 45 "$u" -o "$dest/$f.part"
    printf '%s  %s\n' "$h" "$dest/$f.part" | sha256sum -c -
    mv "$dest/$f.part" "$dest/$f"
  fi
  printf '%s  %s\n' "$h" "$dest/$f" | sha256sum -c -
done < raw/holdout.tsv
