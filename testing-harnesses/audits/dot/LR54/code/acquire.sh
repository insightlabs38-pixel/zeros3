#!/bin/sh
set -eu
a=${1:-assets}
mkdir -p "$a"
base=https://huggingface.co/datasets/sdrbench/hurricane-isabel
curl -fLsS "$base/resolve/147f5278fe9122ee5eff5be467007fcb9e4389dd/files.jsonl" -o "$a/isabel.jsonl"
curl -fLsS https://www.ncei.noaa.gov/data/global-historical-climatology-network-daily/access/USW00094728.csv -o "$a/central-park.csv"
fetch_range() {
  key=$1 file=$2 lo=$3 hi=$4 expected=$5
  curl -fLsS -r "$lo-$hi" -D "$a/$key.headers" "$base/resolve/147f5278fe9122ee5eff5be467007fcb9e4389dd/100x500x500/$file" -o "$a/$key-part.f32"
  grep -iq "^content-range: bytes $lo-$hi/100000000" "$a/$key.headers"
  printf '%s  %s\n' "$expected" "$a/$key-part.f32" | sha256sum --check
}
fetch_range cloud CLOUDf48.bin.f32 0 2097151 95dbba557fecc9545b58a37956950a0b678be73fa9821409c7ce001985e6947c
fetch_range P Pf48.bin.f32 3244032 5341183 a0fa2453423f3625d2aab2db34a37d4967245c845d90dabc399fa42154e9d65d
fetch_range U Uf48.bin.f32 3244032 5341183 a67fd55bd3f8e328704ec35ab5ab4522967bac3c20a843404bf9396b9f2a594f
fetch_range TC TCf48.bin.f32 3244032 5341183 552ea05ffbc2d0fe1134f766ebd3d68a61d5e79cbd404d4439792df43e94f248
