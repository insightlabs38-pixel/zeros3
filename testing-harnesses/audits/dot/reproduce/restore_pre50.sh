#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
root="$PWD"; d=$(dirname "$PWD")
cp df48-raw.go chain48/zeros3.go
cd chain48
while IFS=$'\t' read -r id patch hash;do
 file="$root/overlays/$patch";test "$patch" != @aggregate||file="$root/aggregate.patch"
 git apply --no-index "$file";echo "$hash  zeros3.go"|sha256sum -c
done <"$root/overlays/reproduce/DF48_CHAIN.tsv"
cd "$root"
python3 overlays/MA449/code/port_df49.py df49-raw.go df48-raw.go chain48/zeros3.go chain49/zeros3.go --gofmt "$d/toolchain/go/bin/gofmt"
cd chain49
while IFS=$'\t' read -r id patch hash;do
 case "$id" in DF49|MA449)continue;;esac
 git apply --no-index "$root/overlays/$patch";echo "$hash  zeros3.go"|sha256sum -c
done <"$root/overlays/reproduce/DF49_CHAIN.tsv"
cd "$root"
python3 overlays/MA478/port_df50.py df50-raw.go df49-raw.go chain49/zeros3.go chain50/zeros3.go
sha256sum chain50/zeros3.go
