# MA3095 · Retained publication-unit bytes after segment seal

LR849 measured the duplicate unit copy while the segment was open.
A successful seal syncs the journal, then publishes the existing
segment bytes; this may leave unindexed recovery units in an ordinary
pack. Measure that physical debt and whether the stock count-based
repack selection sees it when every indexed record is live.

Use real txn units and signed deletes in disposable stores. Verify
current and archived bytes, perform the ordinary checked segment
seal, compare the stock selection against a test-only exact raw
rewrite of the same live records, then reopen and verify again.
Count logical unit bytes, actual ext4 extents, and rewrite amplification.
This test does not punch or remove any live unit and makes no
automatic compaction-policy change.
