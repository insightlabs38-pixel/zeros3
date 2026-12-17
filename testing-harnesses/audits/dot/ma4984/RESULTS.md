# MA4984: fresh GC epoch reclaims independently after late reuse

With a real 256-byte staging cap, the first GC-only epoch selected two dead
packs. A concurrent acknowledged PUT reused a digest from one. The first
epoch needed one late record and deferred without unlinking either source.
A fresh explicit GC-only epoch kept the revived source, retired the
unrelated 49,640-byte pack and wrote zero new pack bytes. All 37 bodies,
including the reuse, were exact after reopen and deep verification.
Ordinary and race both passed. The shared MA4982 executable only changes
placement-destination path construction, and this test disables placement.
This demonstrates a safe explicit fresh epoch under this fixture, not a
default auto-retry policy or a test on a filled disk.
