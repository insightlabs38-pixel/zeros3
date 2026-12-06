# MA189: Less movement in resident locator builds
**Selected:** short buckets shift whole records rather than swapping them.
Two extra radix bits are limited to 131,072–262,143 resident rows, where
the shorter buckets can use the new sorter. The partition scratch grows
by at most 96 KiB only in that range. Pack formats, validation, ownership,
ordering and Bloom-filter construction do not change.

| Actual warm OpenStore, controlled repeat | P | Baseline medians ms | Candidate medians ms |
|---|---:|---:|---:|
| 128 × 1,024 rows | 2 | 16.55 / 22.31 | 13.97 / 14.20 |
| 128 × 1,024 rows | 4 | 15.04 / 15.11 | 13.47 / 12.42 |
| 256 × 2,048 rows | 2 | 97.26 / 93.39 | 97.42 / 99.29 |
| 256 × 2,048 rows | 4 | 70.13 / 80.79 | 74.31 / 74.09 |
| 4,096 × 8 rows | 4 | 19.32 / 21.67 | 19.19 / 19.24 |

Each label has 12 samples, two labels per build; current directory inventory,
journal load, pack validation and locator construction are timed. The medium
fixture's P4 total allocation rose ~0.10 MiB; the half-million-row fixture
stayed at ~30.19 MiB. These are generated ext4 packs and an all-resident
open, not saved-generation opens or a guaranteed latency gain.
The broader width setting gained little at a million rows, and reversed
the 512k P2 store's earlier gain, so it is not in the candidate.

### Other investigations
- A cycle carry avoided continually swapping the anchor row. Alone its
  benefit was inconsistent. Skipping unique-row self-copies was also modest,
  so neither is in the patch.
- Exact duplicate allocation is the stronger memory opportunity. A 256-pack
  131,072-row fixture with 37.5% additional copies allocated 25.03→14.35 MiB
  at P4 (24.59→19.64 ms) with the sampled duplicate census. The A/A control
  was 23.13 ms. All primaries, duplicate chains, clashes and Bloom filter
  bytes matched. At the 50%-duplicate synthetic setting allocation was
  20.72→7.27 MiB; at 1% the sampling gate didn't fire.
- Keep duplicate census code as a separate prototype. It adds a sorted
  pre-pass when enabled. A follow-up should test current branch integration,
  proper residency pressure and an inventory whose duplicate rates change
  across tiers/restarts before selecting it.

[Reproduce](REPRODUCE.md); raw receipts and canonical sort checks are retained.
