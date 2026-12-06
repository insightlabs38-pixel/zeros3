# LR143 active: preserve a small cache reclaim granule without more files

Compare MA218's subfile idea to safe on-file reclaim, not a change to
the selected build, sealed packs or data authority. Reuse MA217
standalone slot representations as a base. The offline test first
marks only known discarded slots invalid, takes inward-aligned holes
after joining contiguous dead slots, checks survivors independently
against original body bytes after reopen and refills retired slots.
Use direct ext4 allocation receipts, not apparent sparse file length.

Compare marker-only, separate interior and merged interiors for
both inline and aligned 512-tag geometry in dense, stripe, burst and
irregular layouts. For pressure model compare whole/seg64/exact
ownership/clip/clip-aligned, using LR82's two page-demand traces, not
new real WAN traces. Test 2, 4 and 12 MiB, two forward passes and one
reverse, per-page misses, local logical bytes, evictions and stranded
blocks. Keep host, kernel and production safety limits explicit.
