# MA3548: physically reclaimed loose blocks from aged backlog
SHA-pinned real curl and CMake release bodies, with simulated
initiation order and four copies of the recent eligible release.
Actually ingest multipart parts, retain the latest 72 uploads,
abort 128 in both arms and run native GC. Measure allocated loose
file blocks lost; check exact last-reference identities and all
protected part bodies after reopen. Uniform seeded selection is
a paired control, not a claim about Go map order.

Three ordinary pairs per family: curl median 1.39 -> 2.95 MB
allocated blocks reclaimed, CMake 0.188 -> 0.909 MB; oldest
reclaimed more in all six pairs. Separate race pair per family
matched storage outcome and protected contents. Logical aborted
bytes did not predict the physical difference; the oldest median
was slightly lower on both families. No inference to packs,
remote billing, no-burst traces or deployment-wide performance.

MA3550 compares with the actual incumbent automatic selector
using detached bounded age ranking and a 4,096-upload ceiling.
