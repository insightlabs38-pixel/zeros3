# LR131 complete: compact exact locator boundaries (prototype only)

**Result:** Group 16 adjacent buckets into a base plus byte offsets, using a
wide side entry for dense groups and the stock encoding when a geometry would
cost more. The prototype preserves fingerprints, candidates, full digest
checks, and every disk byte. Only detached read-open builds use it; the
writer and selection ledger remain unchanged.

**Native:** Existing immutable ext4 stores, 65,536 queries per sample, four
hit rates × single/batch × 30 samples for each of baseline, binary-identical
control and candidate. 94,371,840 timed answers were checked exactly across
the two calibrated panels. Reported run-resident estimates (including identical
fingerprints and pack bindings) fell from **3,196,944→2,541,568 bytes** at
1,048,576 rows / 4 runs, and **10,596,360→9,280,512 bytes** at 4,194,304
rows / 2 runs. Run-file sizes were identical (61,890,816 and 245,424,256
bytes). All row reads and hit digests matched. At 4M with 2% hits, batches
ran 104.8/107.0→98.9 ns per query (stock/control→compact); at 20%,
176.1/169.3→158.4. At 1M the shallow 2%-hit scalar cell was effectively even
(167.3/168.9→168.9). A/A variation is large in several cells and stock vs
prototype timings shift with cache/pool shape; these do not establish a
general lookup speedup.

**Synthetic:** At 4M uniform, 16-byte groups reduced just the bucket table
from 4,194,308 to 1,572,868 bytes. On the native-sized 1M uniform shape the
table alone fell ~62.5%. Both sides of binary bucket-density rounding,
two independent seeds, and concentrated prefixes were checked, including
overflows. Speed was mixed at 8M. The 16-bit baseline fell back to a full
table on dense groups, negating its savings in the skew test. Unary plus
sampled Select cut the 4M table to 1,179,664 bytes but made the full span
substantially slower. Sharing work across paired endpoints did not close
the gap. These are tests of portable, small Go adaptations, not a negative
result for the papers' optimized implementations.

**Decision:** Keep the byte-group code and all comparison controls as a
reusable prototype. A follow-up should build groups directly under bounded
metadata streaming and also test newly written/merged runs: the current
read-open prototype first allocates the stock table, so its smaller
retained size does not establish a lower peak or lifecycle cost.
See SOURCES.md for full-paper coverage and native-vs-paper distinctions.
