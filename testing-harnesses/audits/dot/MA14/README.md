# MA14: Multipart list selection, ETags and journal pages

**EFFECTIVE in targeted native tests.** Entire DF32 slice 25882–27845 audited at 923d85ad260e35c603cdb0a66255267dc7682605, from multipart queries through immutable namespace snapshot capture. No code outside the audit archive changed.

| Independent mechanism | Result | Scope |
|---|---|---|
| Bounded part-number selection | 4,096 parts, first 40: 257.7 → 32.7 µs; 33,088 → 320 B/op | Native page assembly and lock; matched −86.9%; small path unchanged |
| Filter uploads before sort | 12,000 uploads, late flat page: 312,616 → 19,640 B/op, −87.4% wall | Native page base; typed sort helps unmarked groups too |
| Do not allocate discarded groups | Late grouped page: 702 → 53 allocs, 324,312 → 313,928 B/op | Repeated/suppressed groups only, not all layouts; noisy wall |
| Stack-decode part ETags | 10,000 parts: 160,070 → 48 B/op, 10,003 → 1 alloc, −32.0% wall | Exact native MD5-over-binary-MD5 representation; tiny-part time unclear |
| Reuse multipart journal leaf scratch | 20,000 references: 5.40 → 2.43 MB allocated/op, −25.1% wall | Native existing-page read/reuse path; identical durable page bytes |
| Direct XML to completedPart | 1,000 parts: 986,755 → 962,180 B/op; 32-part wall +3.8%, all five pairs slower | Exact parsing, but low benefit. Preserved as negative, not in selected stack |

Five alternating base/candidate pairs for each independent test. Early/late/list traces use known valid sizes but synthetic active-upload metadata. CopyObject source proof, frontiers, canonical chunk re-cutting, durable journal syncs and namespace lease semantics remain untouched. Allocation reductions are not necessarily changes in physical storage. Longer and sparse real uploads remain follow-up profiling targets.

### Whole signed handler and attribution

An initialized in-process signed test with 10,000 parts / 12,000 upload records cut the first part page −80.1% (762 → 148 µs) and late part page −25.9%. The late grouped upload handler fell 3.10 ms → 0.49 ms (−84.3%) and 846 → 185 allocs/op. First grouped time varied, though allocations fell from 3,595 to 254. Routes went through real authentication, query, store paging and XML; no transport or write-time claim.

For large *flat* pages, a post-result bounded heap keeps only the requested prefix plus one probe before final sort. Against the already-filtered typed sort, first 20 on 12,000 uploads fell 2.50 → 0.51 ms (−79.1%); late 100 fell −19.7%. The initial heap slowed the small-page fixture +17.0%, so the selected variant requires at least 512 eligible rows and caps the heap lane at 128 requested entries. Rerun small result was inconclusive; same retained slice bytes. Default 1,000-result and grouped pages still use the normal typed sort. Both diffs retained; alternatives/flat.patch replaces patches/uploadfilter.patch.

Exactness: sized cursor/marker matrix, ordered full traversal at multiple Unicode delimiters and group boundaries, exact ETags, native SHA-checked journal leaf bytes and replay, and XML field parity. The affected baseline and selected-stack suites and focused race results are in [qualification](raw/qualification.txt); no full-suite or production validation implied. [Method](METHOD.md) · [Run it](REPRODUCE.md) · [Raw paired deltas](raw/refined-summary.tsv).

Next: apply recent content-defined versioned-page research to immutable chunk-reference metadata (LR8), then resume MA15 reachability/GC. Keep existing content definitions, manifest signature/identity, and actual DF32 lifecycle behavior as controls.
