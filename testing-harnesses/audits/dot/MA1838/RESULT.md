# MA1838: Qualify lazy exact sizing for each borrowed staging slot

Standalone DF79 patch; supersedes MA1832 and contains MA1826/MA1815.
It is not additive to MA1831 or the earlier raw-staging patch. Scope
remains exclusive offline hot raw repack with parallel windows, no
compression or reconstruction, and at least 1 MiB per eligible window.

On the first qualifying use of each slot, inspect future windows of
that slot's parity and allocate to its largest actual span. No reads or
filesystem reservations are performed by the sizing pass. A batch with
only short windows takes no second metadata pass. The owner never
exceeds the prior per-slot limit. Ordinary payload/hash/writer/deletion
gates remain unchanged.

Zero-fuzz exact application, unchanged producer sums, 6 focused tests,
5 race checks and both Linux builds. Exact signed reopened reads, native
pipeline/crash checks, a pending-window abort, and bounded capacity
controls for small, large and out-of-range record windows passed. The mixed-size allocation comparison is from MA1834 below.
No full-suite claim.

See [MA1834](../MA1834/) for the separate prototype measurement (36.88→17.69 MB
allocated on mixed records with 12.96 MB peak owned capacity). This clean
implementation qualifies the scoped behavior, not a process RSS or speed
claim. It does not yet reuse slots across different output packs.
