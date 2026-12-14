# MA3080 · Fewer shards fit 1 MiB better without remapping the default

All 519,516 native page responses matched independent checked bytes.
One, two, four and eight shards used the same total cap as stock 16.
Every 1 MiB lane read fewer total logical bytes, including the curl
stride-17 case that regressed under all three 16-shard remaps.
At 1 MiB, four shards dropped hot misses 475→16 and fit-lane total
bytes to 5% of stock; its least favorable lane still used 83.3%.
One whole-cache shard further cut the curl stride-17 case but would
serialize every hot LRU hit. At 4 MiB totals were flat to about 5%
lower; the tested 32 MiB lanes fit and did not distinguish policies.

Do not change a default from this replay. Compare actual signed warm
concurrency at the explicit small cap in MA3082, and retain the
default 32 MiB and 16-shard configuration.
