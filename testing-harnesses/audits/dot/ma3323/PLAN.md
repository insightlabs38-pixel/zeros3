# MA3323: Read immutable sorted history selection without copying

Current retention selection copies even a sorted list before
sorting/checking or applying keep-last. Price borrowing only
sorted keep-only prefixes versus also borrowing a single
eligible run for arbitrary cutoff. Never assume timestamps
follow sequence order. Fall back to original sort for unsorted
histories. Test sparse interleaving and a reversed control so
added checks or slice growth cannot hide regressions.

Compare sorted/unsorted/duplicate sequence, arbitrary timestamps,
nil/zero/oversize keep counts, and selection identity. Carry the
new path into the actual native prune planning and checkpoint
cases, which must preserve snapshots and current data. Lab only.
