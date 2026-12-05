#!/usr/bin/env bash
# Obtain only exact originally published GNU gzip bytes from the frozen ledger.
set -euo pipefail
dest=$1
mkdir -p "$dest"
while read -r f url digest; do
    if [[ ! -f "$dest/$f" ]]; then
        curl -q -fLsS --max-time 40 "$url" -o "$dest/$f.part"
        printf '%s  %s\n' "$digest" "$dest/$f.part" | sha256sum -c -
        mv "$dest/$f.part" "$dest/$f"
    fi
    printf '%s  %s\n' "$digest" "$dest/$f" | sha256sum -c -
done < raw/holdout.tsv
