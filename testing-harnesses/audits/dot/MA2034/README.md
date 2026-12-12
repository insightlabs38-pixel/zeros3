# MA2034: qualify descriptor-local disk-cache space checks
Pinned DF80/DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Patched engine `9a7e5f01c83a6bbf2645276d6abe1c462b65d856`.

Check the filesystem of the actual descriptor that receives the
write, with Go's descriptor lifetime guard. If it cannot be consulted,
fall back to the existing path check. Same per-page checking, reserve
floor, byte accounting, CRC, close and eviction rules. No cached or
stale free-space estimates.

Exact expected 2,048-page file digest and reopened page samples;
closed descriptor followed the path decision for normal and
insufficient requests. Five focused tests, four race checks, both
Linux builds, regenerated source identity and unchanged O/P digests.
MA2030 saw direct write-wave median CPU 32.57→28.23 ms, not a signed
serving or verify time claim. Standalone audit patch.
