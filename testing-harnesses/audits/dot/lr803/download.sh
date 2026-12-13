#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/fixture"
for k in {4..9}; do
  f="libarchive-3.8.$k.tar.gz"
  [[ -f "$f.sums.txt" ]] || curl -fsSL --max-time 25 --retry 1 "https://www.libarchive.org/downloads/$f.sums.txt" -o "$f.sums.txt"
  sum="$(awk '/^SHA2-256/{print $NF}' "$f.sums.txt")"
  [[ "$sum" =~ ^[0-9a-f]{64}$ ]]
  if [[ ! -f "$f" ]]; then
    curl -fsSL --max-time 90 --retry 1 "https://www.libarchive.org/downloads/$f" -o "$f.partial"
    printf '%s  %s\n' "$sum" "$f.partial" | sha256sum -c -
    mv "$f.partial" "$f"
  fi
  printf '%s  %s\n' "$sum" "$f" | sha256sum -c -
done
sha256sum ./*.tar.gz >../raw/archives.sha256
