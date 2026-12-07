# MA298: avoid one-element scratch slices on a cached page read

**EFFECTIVE for an actual one-page cache call.** When a read is within a single cached page, the caller no longer materializes a one-element list of page pointers. It claims the same ready object under the same lock/LRU protocol and uses the same fill and error behavior on a miss. The final version leaves the multi-page lookup/copy loop intact; the first shared-helper preview made a cross-page read noisily slower.

| Warm native page-cache read | Heap / call old → new | New wall / stock A/A |
|---|---:|---:|
| 64 B within one page | 8 → 0 B | .706× / .963× |
| 4 KiB within one page | 8 → 0 B | .841× / .997× |
| 4 KiB crossing a page | 16 → 16 B | 1.009× / 1.003× |
| 32 KiB crossing pages | 24 → 24 B | .947× / .930× |

The warm timing made zero new signed range GETs. The independent loopback case tests exact short final pages, offset bounds, cross-page bytes and 16 concurrent reads joining one cold page request, on both stock and selected arms. Existing range faults, offload and managed backup tests exercise the rest of the same protocol. This is not a universal signed-object performance claim; actual tiered range geometry is measured independently in MA299. [Reproduction](REPRODUCE.md).
