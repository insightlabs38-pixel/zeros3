# MA2747: borrow one validated framed metadata record for its write

All 24 native runs matched exact final group bytes and reopened
records. The single-frame lane borrowed all 814 inputs, cutting
allocation from 3.25 MB to 2.24 MB (31%, all six pairs). Mixed
groups borrowed nine frames including oversized boundaries and
saved 3.3% allocation. Elapsed only improved in three of six
pairs on both fixtures; no throughput claim.

This is safe only while the synchronous writer owns the borrowed
frame's lifetime. Keep it separate from the owned reusable
scratch in MA2748; if ported together, never reuse borrowed input.
The diagnostic flag and coverage counter are not production code.
