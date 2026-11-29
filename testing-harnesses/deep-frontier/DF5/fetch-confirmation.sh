#!/usr/bin/env bash
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")" && pwd)
dest=${1:?provide a destination directory}
mkdir -p -- "$dest"
while IFS=$'\t' read -r url file sha; do
  curl --proto '=https' --fail --silent --show-error --location --max-time 60 "$url" --output "$dest/$file"
  (cd -- "$dest" && printf '%s  %s\n' "$sha" "$file" | sha256sum --check -)
done < "$here/confirmation-fixtures.tsv"
