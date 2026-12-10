# MA1085: qualified typed Parquet replay portfolio on integrated DF65/66

[Clean patch](typed-parquet-replay.patch) composes the MA1081 fixed-width transfer with the previously separate typed range and leaf-expansion paths. Zero-fuzz reapplication from pristine integrated DF65/66 exactly recreated the staged source. The only producer-stamp edit is the whole-engine source stamp; strict per-kind identity checks pass. Whole replay uses fixed-width transfer but does not change its separate recipe parser path.

The measured comparison isolates parse reuse on top of fixed-width transfer. Each sample covers five local 4 KiB ranges with fresh verified sources and identical bytes and fetch statistics. Final confirmed medians:

| Wide fixture | Process CPU, old → typed | Allocated MB, old → typed |
|---|---:|---:|
| Plain | 13.61 → 7.48 ms (−45%) | 15.77 → 9.05 (−43%) |
| Snappy | 14.09 → 8.71 ms (−38%) | 16.49 → 9.77 (−41%) |

The earlier native pilot gave larger CPU deltas; the final rerun above is the conservative receipt. Narrow timing was mixed (LZ4 allocation −6%, small V2 −33% from a much smaller base). Not a signed transport latency claim. Four real native representations passed exact ordered leaf identities, signed whole/range checks after reclaim and reopen, and deep verification. All four scoped race tests passed, including stock parallel replay and strict producer identity. No format, persistent cache, or production branch change.
