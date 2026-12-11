# MA1556: reuse the temporary disk-cache write frame

Disk cache writes copy a page and its eight-byte checksum trailer
into a fresh frame for one synchronous WriteAt. Reuse only that
temporary frame for normal 16 KiB pages and final partial pages.
Stored pages, cache limits, checksum inputs, framing and the
single WriteAt are unchanged; larger pages retain the old path.

Native A/B: 256 exact read-after-write checks across concurrent
distinct slots, including short final payloads and a 32 KiB
fallback. At 16 KiB, local writes allocated 18,520→88 B/op
(three→two allocations), with all 64 slots exercised per run.
Median wall 7.70→2.95 µs on this local loop; 32 KiB allocated
41,048 B/op on both arms. These are local temporary allocation
and timing measurements, not persistent heap, fsync or WAN claims.
A clean patch and restart/seed qualification follow separately.
