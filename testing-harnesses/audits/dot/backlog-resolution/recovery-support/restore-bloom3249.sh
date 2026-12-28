#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
root=/workspace/scratch/59970b1bf780/zs-pq-bloom3249
mkdir -p "$root"
names=(data_index_bloom_encoding_stats.parquet data_index_bloom_encoding_with_length.parquet)
blobs=(14ad1916831cc5548c44a7b3b3cce6af2dd0c058 5b18eb69b7d25187d4ccfe166a56f4bcbc5a5ea0)
shas=(66d53151197819919343972c997837845503ce82665c9c4481c866ef57dde0eb d4b249e678359ba10739535ea04b082b193008baef157aadc18d20435c9c5fa5)
for i in 0 1;do
 p="$root/${names[i]}"
 if ! test -f "$p" || ! test "$(git hash-object "$p")" = "${blobs[i]}";then base64 -d "studies/3249/fixture$i.b64" > "$p";fi
 test "$(git hash-object "$p")" = "${blobs[i]}"
 test "$(sha256sum "$p"|cut -d' ' -f1)" = "${shas[i]}"
done
