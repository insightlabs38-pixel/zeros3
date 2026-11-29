#!/usr/bin/env bash
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")" && pwd)
split=${1:?split dev or confirm required}
root=${2:?destination required}
while IFS=$'\t' read -r group family file sha url; do
  if [[ "$group" != "$split" ]]; then continue; fi
  mkdir -p -- "$root/$family"
  curl --proto '=https' --fail --silent --show-error --location --max-time 60 \
    "$url" --output "$root/$family/$file"
  (cd -- "$root/$family" && printf '%s  %s\n' "$sha" "$file" | sha256sum --check -)
done < "$here/fixtures.tsv"
