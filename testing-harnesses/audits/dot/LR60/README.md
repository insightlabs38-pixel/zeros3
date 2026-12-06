# LR60: compact exact managed reference streams
**PROMISING for deliberately bundled histories, not a default format change.** Fifteen real DEX/CLR binaries, 7,835 native components and 3,969,403 exact reference boundaries. Six primary papers verified in full. [Sources](SOURCES.md) · [Method](METHOD.md) · [Reproduce](REPRODUCE.md).
 
| Expanded held-out physical price model | Bytes | vs native |
|---|---:|---:|
| Original component layout and native pack codec | 12,358,519 | reference |
| Exact local token dictionary | 12,298,147 | −0.49% |
| Exact shared token dictionary | 12,245,847 | −0.91% |
| Four-target content-defined bundles, split streams | 11,403,099 | −7.73% |
| Eight-target content-defined bundles, split streams | 11,208,697 | −9.30% |
 
The fixed shared preset trial did not amortize its two durable context copies on any individual held-out file. This does not disprove the existing native preset codec or a better training policy. Root/count tables and native physical fees are included above. Full native groups were reconstructed byte for byte, not approximated by symbol frequency.
 
**Bundling penalty.** On local Loop cold group replay, four-target bundled groups were 45.6→176.3 µs, with average compressed group bytes 2,078→9,841. Whole native replay was 384→358 ms, with 173.6→131.9 MB allocated; OS and physical network/device latencies are not included. Keeping both adjacent Loop releases exposed destroyed dedup: marginal cost of the older release rose 277,137→648,806 B. When original component SHA receipts are additionally retained, Loop's total rose 4,124,829→4,177,489 B. That rules out default bundling even though the single release is smaller.
 
**Sticky reuse.** Retain existing exact components byte for byte and bundle contiguous misses, with raw singleton remainders. Four-target offline totals for the real release pairs:
 
| History | Native both | Sticky both | Exact reuse retained |
|---|---:|---:|---:|
| Loop | 4,124,829 B | 4,100,159 B (−0.60%) | 3,568,982 B |
| Calendar | 6,546,577 B | 6,006,537 B (−8.25%) | 254,109 B |
| KISS | 1,834,666 B | 1,711,179 B (−6.73%) | 216,165 B |
 
The no-rewrite incremental variant retains those exact overlaps too and lowers modeled **new** release cost from 278,710→265,206 B for Loop, 3,149,996→2,880,887 B for Calendar, and 810,242→750,277 B for KISS. Loop keeps 1,651 of 1,742 original groups and its compressed-fetch p95 changes only 6,569→7,445 B instead of 23,762 B under blind four-target bundling. Medium/big costs still depend on each original group's size and reuse. The pack and retention policies are experiments, not a proposed stored-format replacement; preserve original exact hashes and cap cold amplification before any integration.

The matched random local replay benchmark confirms that the sticky design almost preserves Loop single-group time (49.7→51.4 µs), but does not erase amplification on Calendar (46.2→152.4 µs) or KISS (40.2→94.2 µs). This supports selective history/cold-policy experiments, not blanket bundling.

Qualification: exact native wire across the whole corpus, complete reconstructed bundled/hybrid samples, 182,763 bounded codec fuzz executions, focused race and vet passed. The tests are research-only, not a production integration gate.
