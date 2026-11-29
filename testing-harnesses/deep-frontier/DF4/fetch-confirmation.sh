#!/usr/bin/env bash
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")" && pwd)
dest=${1:?provide a destination directory}
mkdir -p -- "$dest"
dest=$(cd -- "$dest" && pwd)
tmp=$(mktemp -d -- "$dest/.df4-transfer.XXXXXX")
trap 'rm -rf -- "$tmp"' EXIT
while IFS=$'\t' read -r family url file sha; do
  curl --proto '=https' --fail --silent --show-error --location \
    --max-time 60 "$url" --output "$tmp/$file"
  (cd -- "$tmp" && printf '%s  %s\n' "$sha" "$file" | sha256sum --check -)
  mv -- "$tmp/$file" "$dest/$file"
done < "$here/confirmation-fixtures.tsv"
