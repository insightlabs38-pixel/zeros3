# Reproduce LR137
Restore selected MA209 (../RECENT_DF45.md), use the pinned root Go module
and store_test.go. Copy code/generator_test.go.txt and
code/page_stability_test.go.txt to *_test.go; compile lr137.test.
Run code/run.sh in an isolated ext4 scratch, adjust affinity if needed.
The test reads all native V4 page bodies and verifies the existing archive
and reopened objects at each of four publications. Percent reuse is the
sum of reused bytes divided by sum of current page bytes, per lane/cell.
Offset placement is not included in the hash comparison.

For retained archive packing, compile the export version of the test
instead of page_stability_test (same function name). Use the identical
published seed roots; clone once per 4096/16384 objects and profile
early-insert/hot/scattered/append at seed 43, set LR137_EXPORT to an
empty trace folder, and use the other env settings from code/run.sh.
It emits base + four native archives. Use mkdir packed, then
python3 code/pack.py exports packed and python3 code/rebuild.py packed
exports separately. The writer checks output; the restart reader
rebuilds from the ext4 log and compares every archive. Exclude raw fixture
stores and bulk outputs from Git. Physical bytes use st_blocks, including
generation and per-page file allocation, not hidden filesystem journals
or hardware writes.
