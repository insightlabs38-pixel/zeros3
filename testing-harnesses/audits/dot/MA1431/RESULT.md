# MA1431: a stage-byte cap can block otherwise independent dead-pack reclaim

Two actual raw stores (8 KiB and 24 KiB object bodies), each with one wholly expired pack and one live compressible pack. At a 16 KiB explicit stage cap both mixed passes deferred and reclaimed zero bytes. The existing GC-only control, on the same source afterward and under the same cap, reclaimed the dead pack without writing: 807,728 and 2,381,408 pack-file bytes. Neither failed stage left a current staging file.

The separate floor test emulated spare bytes with a fixture-only stat function. At nominal allowances of 341,569 and 868,568 bytes, the conservative preflight deferred the live rewrite but did retire the dead pack. On independent clones, the exact stage cap at those allowances accepted 308,801 and 835,800 replacement bytes and retired both packs. This brackets genuine conservative headroom on these inputs, but it is **not** real low-free-space validation and does not justify relaxing the filesystem floor.

All original and fallback stores verified deeply with exact retained bodies after restart. The next scoped experiment keeps the stage cap and normal proof path, but retries only the independent dead selection when the first attempt fails before publishing anything.
