# LR906: borrow a fully resident journal scan payload

DF99/100 ordinary/race matched 12 complete and truncated
extents plus a real 4 KiB buffer boundary. Real store reopen
matched history; the ordinary reopen borrowed 2,305 frames.
The bypass still checks CRC and sequence on every frame and
keeps independent buffers when keep is true.

For 28 repeated scans of a 418,260 B journal, the baseline
control medians were 7.40 and 6.65 ms. Borrowing was 5.67 ms
and faster than both controls in four of five matched
rounds. Allocations were about 12.5 KB lower in the batch.
This is warmed scan work, not reopen latency.

Hold the callback-enabled arm. The old scratch slice was
separate from the reader; a borrowed slice can share backing
with later frames. Before composition, prefer a scan-only
arm (no callback) or explicitly bound the callback slice
and verify that every callback consumes it synchronously.
Keep the grouped-journal path independent.
