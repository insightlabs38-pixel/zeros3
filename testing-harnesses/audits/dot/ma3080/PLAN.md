# MA3080 · Small namespace cache, fewer shards at the same budget

MA3078 confirmed substantial 1 MiB locality loss from stock shard
placement, but all simple remaps worsened one curl stride. Compare
1/2/4/8 shards with the original 16 and unchanged A/A, keeping total
cache bytes and checked page reads exact. A small-mode page-group
mapping balances each aligned contiguous group; one shard has no placement
assumption. Test both release page trees, fits/oversize/strides and
the 32 MiB reference. Queue any concurrent throughput validation only
after finding a sizing policy that avoids large total-read regressions.
