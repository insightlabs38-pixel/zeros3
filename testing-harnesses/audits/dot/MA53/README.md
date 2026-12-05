# MA53: Scoped authority checks and verified posting opens, EFFECTIVE
Pinned DF39 a87a40f. Reviewed AuthorityReadCost through immutable posting-run encoding (lines 86886–87370). No production branch, persisted format, wire bytes, or checking rule changed.

## Ready as separate patches
- **Validate the source closure, not every unrelated body before CopyObject/RestoreObjectVersion.** The full inventory belonged to a reachability report the old caller discarded. Still resolve every source record, dependency, depth/size rule and physical component. With 1,024 valid unrelated records, actual grouped CopyObject dropped from **602,328 to 97,238 B/op**, and median **1.95 to 1.40 ms** across three paired runs. The lower-level check went 1.89 to 0.155 ms loose and 0.756 to 0.143 ms grouped. The 64-record copy timing was not a repeatable win.
- **Use one bounded reader for the directory and body, and validate buffered postings in batches.** No second raw directory allocation and no per-posting copy into a scratch array. On regular files, 260,000 postings opened in **5.00 to 3.62 ms, 606,769 to 336,324 B/op**; 65,537 postings in **1.21 to 0.792 ms**, with matching full-file hashes and ordering. The largest input read the identical 2,862,176 bytes through 46 rather than 43 ReadAt calls. Directory-only timing did not consistently improve.
- The separately applicable scope and directory+reader diffs compose into selected.patch. The published branch retains tested patch artifacts; it does not take over the live engine.

## Keep independent
- **Pin-only cost without a discarded destination slice:** identical logical accounting across 224 real loose/grouped pin, delta, repeat and no-body comparisons, plus real cache eviction. Allocation 3.16 to 1.78 MB for the large clamped Lua range. The built-in CLI asks for 4 KiB, where 62.9 to 58.8 KB is modest and wall time did not improve reliably. Keep as a separate experiment.
- **Ordinal virtual map:** exact 131,072-slot controls. Fanout-32 used 46.13 to 34.09 MB in isolated construction; one chunk per body went 46.16 to 54.28 MB. Native small/large results are mixed. Sorted inventory saves some heap, but slowed the wide native rebuild. Preserve both, no default.
- **Batched file writer:** full ZSR1/ZSR2 bytes identical. Largest writer timing improved, but the 65,537-posting lane did not; do not promote a general writer change.

## Evidence
Stock and independent patches match actual copy/reopen, 44 physical-miss/virtual fallback reads, first location and generation refresh, cost outcomes, and complete posting files around format boundaries. The final qualification includes actual grouped and loose restore, ordered cache eviction, normal short-file rejection, existing similarity-publication/authority regressions, the focused race detector, and a stdlib-only standalone build. Paths and raw results are in REPRODUCE.md.
