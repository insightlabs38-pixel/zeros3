# LR126: The price of merging expiry-cohort pack tails
**No engine change.** Adjacent short-tail merging could trade rewrite volume
for fewer live packs, but none of the eight primary histories saved at least
30% of the excess pack-epochs while adding at most 10% rewrite bytes.
Pure lifetime classes still saved 84–95% of writes over arrival order in
those histories, with 1.55–3.06× as many live pack-epochs.

## Primary: 512 KiB, collect at 50% dead
Ranges across four release pairs and two retention histories. All byte
measurements below use the same native codec and reachable graph.

| Lane vs hard expiry classes | Excess pack-epochs removed | Rewrite change |
|---|---:|---:|
| 64 KiB/pack/epoch modeled price | 0–28% | −1% to +88% |
| 64 KiB price + first-rewrite guard | 0–25% | −1% to +46% |
| 256 KiB modeled price | 32–63% | +53% to +366% |
| 256 KiB price + guard | 32–63% | +51% to +329% |

The downside is concrete: libarchive rollback/pin history moves from
2,521→1,925 pack-epochs at the high guarded price, but copies
1.72→2.60 MB and charges 8% more allocated byte-epochs. Curl's stable lane
merges nothing at the 64 KiB price. Native shock snapshots put the soft
64 KiB lane at 39 vs 43 packs (libarchive) and 40 vs 47 (LZ4), with 32–45 KiB
more allocated disk. Native open time was noisy below one millisecond;
the largest logical pack-count reductions do not establish a latency win.

## Evidence
648 cells across three capacities and three reclaim rules, plus an earlier
independent build with 504 matching common cells. Every live graph checked
at every tick, 216 native sampled pack checks in the final panel, and
240 exact CAS-based full-root restores across 24 reconstructed native
local inventories. The latter are frozen checkpoints, not live repack or
a remote workload. Release windows are authentic; update, expiry, and
later pin notices are generated. See [sources and derivation](SOURCES.md).

At 128 KiB there are two positive cells at a lower price, not a universal
case. Avoid a default tail merger. The more interesting follow-up is
durable staging across short flush windows, with an explicit price for
staged bytes and queue time; it attacks undersized tails without having
to mix incompatible lifetimes in the same immutable file.

The model uses 4 KiB rounding; the native temporary filesystem type was not independently recorded.
