# MA3066 · Retest the ten fast-lane failures after restoring exact prerequisites

MA3062 ran all 2,290 official fast-lane selections. The reworked
inventory test passed. Seven failures were historical-binary lookups
in a stage without Git history and three were absent vector files.
Restore the exact vector blobs and build the genuine older engines
from their pinned source blobs into t1run's existing historical
binary cache. Keep DF94 production and the MA3055 test patch unmodified.
Rerun only those ten and the inventory test. Preserve the original
lane and report the targeted result separately; no new full-suite claim.
