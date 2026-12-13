# Compare locator layouts against the exact owner

Two immutable MA2768 pack populations, original owner engine plus
two diagnostic bounds representations: 20-byte base/16 ends,
and 24-byte base/17 offsets including zero. The latter removes
the local first-bucket branch; resident savings can be smaller.
Identical owner placebo uses the exact owner binary.

Twelve order-balanced rounds split by hit mix and point vs batch
mode. Require every descriptor, row count, unchanged file digest
and dense overflow control. Compare retained run index memory,
open allocations, and CPU/elapsed against each exact owner path.
Reject a layout with less than 18% retained savings on either
cohort or a normal probe mode where CPU or elapsed is more than
8% worse in at least 9/12 pairs without an equivalent placebo
effect. No mode is allowed to reduce CRC or row validation, and
no individual benchmark ratio is an engine-wide speedup.
