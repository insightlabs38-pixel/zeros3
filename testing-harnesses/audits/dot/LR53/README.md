# LR53: Exact staged Parquet delta lengths

**EFFECTIVE.** [Sources](SOURCES.md) include seven complete primary documents and Velox’s June 2026 decoder report. The [qualified patch](patches/qualified-after-ma89.patch) follows MA89 and does not replace the original file layout, deltas, padding, or authenticated output.

| Native page measurement | Before → after |
|---|---:|
| SQLite-source plain delta unpack | 25.11 → 4.15 µs; 16,245 → 8,307 B/op |
| SQLite-source plain page round trip | 203.87 → 72.59 µs; 648,382 → 169,404 B/op |
| Go-source plain page round trip | 130.09 → 38.69 µs; 699,755 → 170,130 B/op |
| libarchive-source Snappy page round trip | 198.70 → 72.12 µs; 677,795 → 175,968 B/op |

- **Retained:** stage up to a 32-bit word of packed input at a time and fold deltas into the same unsigned modulo-32 accumulation. Reads stop inside the checked miniblock, with exact original consumption and signed nonnegative lengths. Use an int32 length vector (the old valid range fits exactly), and pre-size output within bounded allocation rules. The isolated reserve produced most of the allocation improvement; the unpacker made the main CPU difference on the prefix itself.
- **Alternatives not promoted:** raw word windows, four-value lanes and direct widths help some prefix-only lanes. The byte-aligned specialization reached 0.838× on SQLite unpack but 1.013× on the complete page round trip versus the retained candidate. Measured Go-source widths center on 5–7, SQLite on 8 and libarchive on 7–8. This is why one manual layout-tuned kernel is not a default across workload families.
- **Engine-level measurements:** whole ingest for the three tested families improved to 0.67–0.71× paired median and smaller heap totals. Whole replay ranged from 0.68–1.02×. The first Go 4 KiB lane was slower/noisy; 10 separate alternating retests gave 0.864× paired median and stable 715→499 KB allocations. No universal range latency or on-disk-size improvement is claimed.
- **Qualification:** all 146 physical Arrow pages across 240,000 original source records, independent oracle for 1,980 width/count/truncation cases, preserved old mixed legacy page, six matching native recipe/replay receipts and 30 exact slices, 12 signed responses after three objects reopened and verified. Race suite, standalone build/vet, exact patch application and 289,616 differential fuzz executions passed. No change to persistent representation or codec policy.

[Reproduction](code/run.sh) · [benchmark summary](raw/summary.tsv) · [raw trials](raw/timed.txt.gz) · [exact evidence](raw/exact.txt.gz). MA90 resumes DF40 line 126836 with the qualified delta work in hand and moves into encoder framing and component assembly.
