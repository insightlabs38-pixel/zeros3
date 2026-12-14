# MA3095 · Retained publication-unit bytes after segment seal

Measure how much of a sealed pack is authenticated publication-unit
data that recovery no longer needs. Prove attribution against the
real sealed index, liveness set and recovered journal. Compare the
existing byte-utilization selector with a test-only exact raw rewrite
in four payload-density lanes, and check current and archived bytes
after reopen. Count actual ext4 extents and copied bytes, separately
from a model of wholly covered blocks. Do not punch pack data or
change a checksum, pack format, default, or fault-recovery rule.
