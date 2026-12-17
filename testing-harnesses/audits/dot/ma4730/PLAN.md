# MA4730: follow local and remote tiny-pack bytes across partial expiry

The single-survivor test showed a remote retention penalty after
coalescing independent roots. Compare distinct real root lifetimes
at 24, 16, 8, 1 and 0 survivors. Expiry follows either whole current
remote groups or interleaves their members; no prediction assumption.
At each step use exact local prune/GC and signed collection, compare
signed listings to the initial verified catalogue, and deep-verify
the remaining bodies. Capture allocated cold-directory blocks and
remote object bytes at the same point. No production or external
state change; fixture service is managed and in-process.

The first full test-package compile was killed before any phase
ran. Retry compiles the same complete engine with the fixture and
the exact small in-process DF22/DF38 helpers from the pinned source,
so unrelated test source does not contribute to the compiler footprint.
