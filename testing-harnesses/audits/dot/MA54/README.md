# MA54: Exact catalog staging and bounded run merge, EFFECTIVE
Pinned DF39 a87a40f. Reviewed the catalog stage through incremental journal additions (lines 87371–88048). All variants were tested on pinned source; output catalog IDs, posting order, storage format, and validation rules stayed the same.

## Qualified patch set
- **Verify repeated immutable manifest references once per fenced build.** The same UUID and expected manifest SHA remain in stable order; distinct expected SHAs are never dropped. The 384-snapshot clone went from 6,547 candidate refs to 19. Independent native full build fell **78.12 to 26.79 ms** and **20.27 to 10.34 MB allocated**; prune-refresh **112.49 to 24.54 ms** and **29.22 to 11.55 MB**. The thin and 64-root fresh catch-up clones preserved catalog identities and kept their distinct policies.
- **Do not convert an already verified binary journal digest through hex.** The 16,384-frame valid local suffix went **9.79 to 6.78 ms, 14.13 to 12.03 MB allocated**; actual mixed JSON/binary/prune receipts remained identical. That is a replay-component benchmark, not a claim about all refresh time.
- **Merge large immutable tails without building a second posting array.** Count buckets, then emit exactly sorted rows from eight input spans. The 256,000-posting regular-file test went **43.95 to 25.51 ms**, unchanged **6.12 MB allocated**. All three standalone streaming pairs were faster. Only compactions at **131,072+ postings** use the heap; below the gate the original in-place sort and per-entry write loop remain. The new mode still retains one bounded input array. It is not fully out-of-core compaction.

## Kept as independent evidence
- Materialized heap: faster at the large size, but +4.10 MB allocated. The extra array is unnecessary.
- Same-pass validated expansion: saved ~526 KB of reader scratch, but its large-case timings were unstable, including in the streaming composition. Keep exact patch, do not recommend as a default.
- Refresh metadata memo: useful against stock on the duplicate-heavy case but nearly redundant after identity deduplication. Keep separate exact proof, not selected.

## Qualification
The selected three-pair recheck confirmed **49.99 to 26.83 ms** for the large tail, still 6.12 MB/op, with all large pair ratios 0.40–0.59. Medium compaction and fresh catch-up had no consistent timing change (paired ratios 0.81–1.06 and 0.89–1.12). The dense refresh baseline varied between runs, but all selected pairs still favored the patch. Raw timing ranges, the earlier dispatch screen and the scoped decisions are preserved.
Stock, independent and selected/composed patches agree on physically cloned full/refresh catalogs, the held-out burst, complete encoded runs at four directory widths, and the real mixed journal suffix. Exact stage digest/name normalization, sorted-ID/descriptor refusal, the gate neighbors, affected index lifecycle tests, a focused composed race run, and both standalone builds are recorded in raw/. REPRODUCE.md explains paired end-to-end and component timing separately.
