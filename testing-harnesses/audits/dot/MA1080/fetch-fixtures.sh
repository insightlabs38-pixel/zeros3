#!/usr/bin/env bash
set -euo pipefail
# Run from the arranged native audit work root, where this stage is ma1080.
rev=18d17540097fca7c40be3d42c167e6bfad90763c
mkdir -p ma1080/fixtures
for f in byte_stream_split.zstd.parquet byte_stream_split_extended.gzip.parquet datapage_v2.snappy.parquet page_v2_empty_compressed.parquet; do
  curl -fLsS --max-time 30 "https://raw.githubusercontent.com/apache/parquet-testing/$rev/data/$f" -o "ma1080/fixtures/$f"
done
sha256sum -c ma1080/raw/input-pins.txt
