# MA2913 · Reuse validated seal input and rows during grouped index reload

A full grouped reload already applies sealed rows then discards them.
Reuse bounded raw CRC input, bounded value-only row capacity, or both
only in that caller. Small reservations, large seals, torn/unsealed
tail scanning, and point refresh keep existing behavior. Scope raw
reuse to <=1 MiB and typed reuse to <=16,384 rows. No mutable field or
slice from one seal may alias the next group's retained output.

Baseline is MA2889 (already reserves valid seal rows); MA2894's
slower two-pass direct replay is excluded. Compare authentic DF91
sealed groups and an explicitly repeated-sequence stress cohort
derived from the same CRC-valid native files on ext4. Independently
check all latest locations, full older lists, group bytes and active
tail. Benchmarks are grouped reload CPU/allocation, not HTTP or cold
physical media. If reliable, follow with true mixed-history signed
open, faults and reuse-boundary race controls.
