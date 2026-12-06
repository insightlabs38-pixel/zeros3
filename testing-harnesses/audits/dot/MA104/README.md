# MA104: native DEX offset inventories and exact position lookup
**EFFECTIVE** for scoped allocation and encode reference lookup. All 90 settings from 15 genuine binaries rebuilt exactly; ten real DEX inventories, ordinary read-fault traces, and 35,840 separate coarse-index comparisons matched. [Method](METHOD.md) · [Reproduce](REPRODUCE.md).
 
| Native local stage | Original measured stack | Qualified or isolated candidate |
|---|---:|---:|
| Loop offset inventory and hash construction | 25.08 MB, 533 allocs / 72.47 ms | 16.55 MB, 211 allocs / 69.16 ms |
| Calendar offset inventory and hash construction | 10.98 MB, 421 allocs / 36.58 ms | 7.23 MB, 187 allocs / 33.01 ms |
| Loop offset-token emission (193,665 actual positions) | 10.39 ms | 7.89 ms bands only; 6.89 ms with dense ordinal |
| Loop complete local encode | 433.56 ms / 113.58 MB | 397.44 ms / 105.06 MB |
 
The memory win comes from exact span presizing. A one-pass run inventory bounds later scanning where native type runs are contiguous; fragmented types retain the same full scan and order. Loop reserve-only has the same bytes and timing within noise of the combined scan variant. A 257-entry band table is allocated only for lists of at least 512, shared by offset kinds of one type, and only narrows the original lower-bound search. No actual same-position last-reference cache was added: Loop saw just 4,762 immediate per-kind repeats (~2.46%). Typed search alone did not have a reliable win. Dense ordinal only bypasses generic handle search when uniqueness and original index order are already established.
 
All sizes are Go allocated bytes, not retained heap or RSS. Timing is three processes on one CPU; native encode results are neither end-to-end signed HTTP nor a storage/remote claim. Generic read trace, every offset, exact per-token wire sequence and full reconstruction are unchanged. No production branch changes were made.

Focused managed root tests, the fidelity race subset, standalone vet, and the single-file executable build all passed.
