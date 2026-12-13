# MA2497: does faster commit-row formatting transfer to signed replication?

Use MA2473's descriptor plan and MA2491's exact formatter, comparing duplicate stock against the candidate in one native process. Prime only the payload chunk, then replicate to fresh keys, so each transaction really negotiates and commits metadata but reuses the same payload. 320 descriptors provide a fallback-path control; 8,192 short repeated descriptors deliberately stress metadata. Verify all final bodies and public stats, measure encoding separately from total signed loopback and keep allocation counts. Never claim ordinary transfer throughput from this fixture.

## Result
All 30 signed transactions published byte-identical destination objects and reused all existing payload chunks. With 8,192 references, median JSON encoding was 0.668 ms versus 2.65/3.32 ms A/A, whole signed-loopback median 45.5 versus 51.2/52.6 ms, and total allocated bytes 23.90 versus 27.94 MB. With 320 references the candidate used the stock fallback and whole timing/allocations tied within A/A. This is an actual result for metadata-heavy, fully warmed payload reuse; it does not generalize to normal transfer throughput.
