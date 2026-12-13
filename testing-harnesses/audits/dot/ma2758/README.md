# MA2758: portable regression for fully live groups

The extracted Go test uses the existing B9 store fixture and ordinary
512 one-piece authority records. Close and reopen before maintenance
so the guard must work with counters reconstructed from disk.

The exact owner engine fails the intended assertion: the first pass
moves five full all-live groups and copies 40,890 frame bytes. The
sealed MA2754 source passes, with both maintenance passes reporting no
copies or compaction. The script requires the expected negative
assertion, not just any owner failure. MA2761 separately covers
object-level correctness, retirement and signed ranges.
