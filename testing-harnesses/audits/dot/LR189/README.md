# LR189: Compress the geometry, not the digests

**Promising only for metadata-dense packs; no format change.** Existing pack rows use 52 bytes including the full 32-byte digest. Preserve every hash, codec, stored/logical size and exact physical offset. Contiguous records let a block carry one offset anchor; variable-length metadata can elide the duplicate length or compress only its own column. Compare raw-row zlib, pair varints, equal-length elision and side-stream zlib with independent directories and checksums. Every model reconstructs the original 52-byte row stream exactly.

Projected 256-row pages, including their directory and checksums:

| Native pack | Old index → side-stream | Whole-pack reduction |
|---|---:|---:|
| 32,768 signed tiny objects, 65,536 rows | 3,407,872 → 2,117,889 B | 7.66% |
| Native 40,000-row namespace fixture | 2,080,000 → 1,293,261 B | 6.82% |
| Three larger-record hot/cold/upgrade packs | 2–20 KB per index before layout | 0.025–0.038% |

The row-elided signed fixture was 2,267,144 B (6.77% projected whole-pack gain) without zlib. The three synthetic families and three seeds reproduce the same separation: metadata-dense wins, large payloads dwarf it. Projected full protected point-read units are ~8.3 KiB rather than a bare 52-byte fixed row at width 256. That does not imply 8.3 KiB of actual storage I/O, nor that the existing cache or disk-read path reads exactly 52 bytes.

With data already resident, Go checked and materialized the entire largest native index in 0.212 ms fixed, 0.772 ms elided, 2.152 ms side-zlib, or 1.217 ms with a reused bounded side decoder. Reuse reduced side decode from 10.76 MB to ~1 KB/op, not its wire byte count. One elided point read verifies its whole page and scans metadata prefix (1.23 µs); reused side-zlib reconstructs a page (4.47 µs). The 5 ns direct cached copy is a lower bound with no fresh checksum and not an equal-work comparison. Single-bit frame damage refusal and 1,000 selected window round-trips passed under race. No runtime/format or migration experiment, remote range measurements, or body-integrity changes.

Reproduce the Python model with seeds 121/421/702 and the original MA344 pack as --native-large. Held-out packs in order are MA218 hot seed, its cold counterpart, MA210 large-1, and MA205 upgrade-store; verify row SHA/count with holdout-inventory.tsv. Go uses these same native packs via LR189_NATIVE and LR189_HOLDOUT for the 65,536/40,000-row cases. Go tests and BlockDecode/Point (GOMAXPROCS=2, GOGC=73, 60 ms, five samples); code/aggregate.py emits medians. See [primary sources](SOURCES.md).
