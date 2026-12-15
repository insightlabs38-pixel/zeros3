# MA3698: clean two-copy elimination for large stored ZIP reads

Carry only MA3672's proven guards onto the exact DF106/107
owner. Directly emit large singleton STORED batches and
avoid the redundant read-ahead copy for STORED spans ≥16 MiB.
A STORED segment's entire original verified ReadAt must
succeed before its writer sees bytes. Leave small archive
behavior, compressed worker state, read verification, and
the persisted format unchanged. Verify large real native
archives and short reads, signed ordinary/partial ZIP
serving, stored/learned integrity, race, and both builds.
MA3694's small clipped bound remains a separate experiment.
