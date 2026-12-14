# MA2865 — Price bounded fresh identity overlap in full dense reopen

MA2859's native identity-only lane gained wall time with two and four
workers, but warm identity CPU and temporary memory rose. Test whether
real full read-only reopen benefits versus the forthcoming clean
fenced binding candidate. Compare direct serial against 2/4 workers
using the identical immutable 4,096-by-four V2 packs, persisted manifest
and signed objects. Keep the frozen identity map read-only until all
workers join; commit the same observations in first-run order.

This is diagnostic only. Limit workers to fresh local non-cold
identities and at least 2,048 distinct packs; a cached/mixed/remote
case remains on the serial observation path. No changes to checksum,
full ID, physical byte, size or row coverage validation.
