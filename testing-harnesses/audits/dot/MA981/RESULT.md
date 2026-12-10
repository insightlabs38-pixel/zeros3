# MA981: selected ZIP and SQLite patches qualify on integrated DF65/DF66

Pristine baseline: commit `097a411a83bf7e7a323ddc16d3c9f05e929b0b40`, Git engine blob `ad201b7b62de76304dc5e85d80a3d9c9cb400a08`. The MA973 ZIP composition and MA974 short SQLite stage apply with zero fuzz after replacing only the old producer stamps. This combines unrelated features for qualification, not a required install. Changed root test blobs were verified against the integration tree.

Scoped races passed 150 exact signed comparisons across ZIP and SQLite, native whole controls, and the direct late-producer-error test. The separate descriptor and producer identity lane passed. The patch reapplied byte-for-byte and standalone Linux amd64/arm64 builds passed. Patch SHA-256: b2f4c1fcc4ff6162e5d96ea8be0f82af27ab6ab250e83b0237df633ff94660ce.

This is forward compatibility, not a new performance measurement. Earlier reported timings remain pinned to DF64 and should not be automatically credited to the integrated baseline. No full-suite claim and no writes to the development branches.
