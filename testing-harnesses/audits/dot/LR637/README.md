# LR637: repeat tier placement and price current reads

On the same three ext4 versioned release stores as LR636,
ran the existing rebalance/offload workflow a second time before
reading any current objects. In all six lanes the second run
offloaded zero additional packs and allocated file blocks stayed
identical. Current signed full GETs then read all acknowledged
objects exactly, using a fresh client for the remote endpoint.

| Family | Default: keep current hot | Explicitly offload current data |
| --- | ---: | ---: |
| curl | 0 remote GETs / 0 bytes | 6 GETs / 4,208,327 bytes |
| nginx | 0 remote GETs / 0 bytes | 2 GETs / 1,289,211 bytes |
| zstd | 0 remote GETs / 0 bytes | 4 GETs / 2,473,324 bytes |

Stock historical offload can therefore free local space without
adding remote traffic for these current reads. Pushing current
data cold buys more local space at the cost of remote data access.
These are fixture-level results, not deployment-wide cost or
latency estimates. Deep reachability verification passed afterward.
Reproduce as in LR636, with LR637_EXT4 replacing LR636_EXT4 and
go test -short -v -run '^TestLR637PolicyRebalanceIdempotenceAndReads$' -count=1 .
