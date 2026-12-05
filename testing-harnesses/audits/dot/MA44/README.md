# MA44: authority record serialization and piece traversal

**Verdict: EFFECTIVE in scoped record work.** Closed DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43`, lines 80004–81496. [Method](METHOD.md) · [Reproduce](REPRODUCE.md). The compound reference is fully exact; keep the no-benefit enumeration variant separate from recommendations.

| Lever | Result |
|---|---|
| Exact-size marshal | A record with 8,192 pieces uses 1.54→0.29 MB/op and 27→1 allocations. Native wire bytes and checksum unchanged. |
| Validated exact parser reservation | That record uses 1.38→0.33 MB/op and 22→3 allocations. A bounded heuristic cap reduced count but barely reduced total bytes. The full reserve is preceded by a complete piece-length check. |
| Simplify loose record path | Same 1,000 path strings and 402→226 B/op, 7→4 allocations. In the 20,000-iteration one-P control, median paired local elapsed was 0.626×; no inode or disk I/O eliminated. |
| Definitively unequal record comparison | A changed large record's generation no longer needs two marshals: 3.07 MB/op→0 on that branch. Potentially equal records use the original canonical comparison, and mismatches during reload are not ordinary GET traffic. |
| Exact-size base dictionary assembly | Sixteen segments produce the same 16 KiB with 54,528→16,384 B/op and 7→1 allocations. |
| Native piece cursor | 600 exact differential ranges; 11% lower median nearby 4 KiB and 6% lower whole-hot local time, same allocations. Uses cached data; not a storage or signed service speed result. |
| Skip first sort in combined enumeration | Same canonical outputs, but no stable OS-inclusive benefit. Keep separate as a negative control. |

**Qualification:** seven record shapes, a 1,024-file enumeration, fixed dictionary and path checks, 600 range geometry cases, grouped/reopen/reclaim and existing malformed/repair controls, concurrent grouped race run, standalone build. 48 signed scratch operations across actual loose and grouped record stores. The separate final one-P composition run reconfirmed 63.3% and 57.8% of stock local elapsed for large marshal and parse, respectively, with identical wire and the same major allocation savings.

**Recommendation:** Start with the independent serializer, validated parser, and dictionary patches. Reevaluate the cursor on workload geometry and the lexical path change on the target host. The full tested compound is available, not a rationale to take the no-benefit enum or change sorted/grouped behavior. No byte format, commit ordering or storage ratio changed.
