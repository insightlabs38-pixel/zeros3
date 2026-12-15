# MA3429: exact owner redo preflight, by journal geometry
For 4,096 real retained units, original preflight performed 4,096
reads of already present frames. Up to 128 KiB contiguous windows
reduced this to 4 dense or 180 when multipart records intervened
every 23 units. Interleaving after every unit correctly stayed at
4,096 reads. Exactly 446,464 bytes were compared in all ordinary
fixtures; no gaps were read. Reusable scratch alone removed about
4,096 allocation calls from each redo preflight regardless of shape.

Contiguous and periodic-gap warm preflights finished sooner in all
six pairs each; every-unit gaps split evenly. Not a device I/O or
full owner-open claim. Normal/race kept intact journals byte-identical,
passed lost/torn/holes/zeros, restart idempotence and gap refusal.
Injected wide read failure fell back once and stayed on exact reads.
The separate finite model matches 90,112 ordered read/mismatch cases.
MA3433 independently gates the clean combined change.
