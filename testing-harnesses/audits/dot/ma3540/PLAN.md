# Real maintenance expiry plus physical part cleanup
Compare stock and width-16 expiry through full online maintenance
with GC and 130 expired multipart sessions carrying actual loose
chunks. Also retain protected uploads with shared and unique data.
Two cap-limited passes under both journal versions: verify expiry
counts, exact protected parts after reopen, actual reclamation of
unshared expired data, and equal outcomes for both mechanisms.
This is a loose CAS test, not a pack-compaction, power-loss or
production throughput claim.
