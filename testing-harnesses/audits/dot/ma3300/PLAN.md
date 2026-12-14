# MA3300: Clean lazy remote read-ahead and settle

MA3297 separately knew an unrelated store causes eight signed-read
config opens and two Verify config opens, and its candidate removed
all eight plus one Verify probe. The remaining call was the footer
that waits on already-started background fills. Look up an existing
client for that barrier: a root that never started a client has no
such fills, and close drains fills before removing its client.

Qualify a single optional stamp without retry/coalescing changes.
A correctly configured local store should remain uninitialized
during signed reads and deep verify even while another store is
using remote stubs. Demand/prefetch must still initialize that actual
peer from cold; an admitted background epoch must still be drained.
Require exact signed bytes, adaptive range parity, producer and
both architectures, ordinary/race results, and inverse.

Hold this too-broad draft. The original outer no-stub condition
must remain at Verify's wait barrier. See MA3302; do not use MA3300
as the remotely qualified patch even if the original tests pass.
