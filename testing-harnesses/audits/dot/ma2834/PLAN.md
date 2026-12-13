# MA2834: compose the two qualified online retirement patches

MA2830 and MA2831 touch the same commit region. Compose their runtime
changes on the exact pinned base, regenerate producer/source stamps
once, and check unchanged producer closures and exact reapplication.
Retain a combined artifact for users who choose both; keep the
independent artifacts when only one is wanted.

Run the intersection of needed checks, not another performance matrix:
large planning guard, empty/cancelled snapshot invariants, old readers,
republished targets, producer identity, race and both Linux builds.
Do not fold in the still-independent reload-side experiment.
