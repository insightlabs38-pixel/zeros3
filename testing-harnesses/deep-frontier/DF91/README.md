# DF91 — authority record storage and physical metadata frontier (IN PROGRESS)

Pin research/next 690e79c4 (DF89_COMPLETE DF90_COMPLETE DF89_DF90_INTEGRATED). Status: incomplete; see STATE.md.
Lab: code/zeros3_df91lab_test.go.txt (tag df91lab), N distinct one-chunk objects given pin records through the
production authPublish path; footprint by st_blocks, publication, reopen, 20k hit + 20k negative lookups with an
exact inventory oracle (authFiles vs the lab's live set), churn by authRetireMany, agCompact, deep verify.
Literature: LITERATURE_NOTES.md (LFS cost-benefit cleaning, WiscKey GC ordering, SILT index tiers, restic prune,
perf-book measurement notes).

**Cost map (raw/n50k.g*.txt, 50k pin records of ~89 B).**
| | loose (default) | grouped (recgroup) |
|---|---|---|
| allocated per record | 4249 B (50,000 files, 257 dirs) | 133 B (5 files) |
| publish p50 / p99 | 273 / 698 us (file+fsync+rename+dir fsync) | 96 / 259 us (append+fsync) |
| warm hit p50 / p99 | 8.8 / 25.6 us | 1.4 / 3.1 us |
| negative lookup p50 | 6.7 us | 3.0 us (legacy-file probe + second refresh) |
| deep verify | 2.07 s | 1.44 s |
Every GET in a store holding any record calls authLoad, so the negative path is on the ordinary read path.
Compaction after 20% uniform churn moved 0.56 byte per byte reclaimed.

**Grouped default.** Grouping dominates loose on footprint (~32x), publication (~2.8x) and lookup (~6x) at every
measured count (2k, 50k). Making it the native default raises "recgroup" on first publication (old readers refuse)
and B9 recorded that 11 existing tests edit bodies/<hh>/*.body files directly; switching the default therefore
needs those tests pinned to the legacy layout. That changes existing tests and needs explicit owner approval; not done.

**Retained so far: packed resident index.** agLog.win holds 16-byte agSlot values (seq/off/len as uint32 plus kind)
with an exact wide-location fallback map; A/B at 100k grouped records (raw/idx.*): -2.1 MB heap (~21 B/record,
~28% of the index), reopen and lookups unchanged within noise. Correction: the ~470 B/record heap growth in the lab
is mostly namespace state of the 100k objects, not the authority index. Two existing B10 tests that inject stale
locators now call x.put instead of assigning x.win (same state, same assertions).
Tests so far: authority/B9/B10/C2/GF2/DF82 focused set native 152 pass (DF45 digest regenerated after), grouped mode
B9/B10/C2 38/0, targeted -race on concurrent/stale-view group tests clean.
