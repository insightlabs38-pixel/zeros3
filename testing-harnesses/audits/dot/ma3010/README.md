# MA3010 · Standalone verified bundle planner

[sealed-df9293-bundle-planner.patch](sealed-df9293-bundle-planner.patch)
applies to DF92/93 close `619728c8156c3cf814211c0eee9e356c83e35194`
(engine blob `bcdd973656f44d850732d9949b40186f7c7b0b07`).
It uses validated binary manifest rows and a bounded exact map
before canonical sorting on heavily shared plans. The bitmap
only selects a route. Every manifest still gets the full hash,
same occurrence budget, length validation and order. Current
bundle formats, writer, importer and inspect are unchanged.

MA3007 matched all 108 whole export hashes and statistics.
Changes-only delta CPU fell 31–69% across three lanes, and
mixed full-export CPU did not materially change. The source
patch is independent of the catalog/reachability portfolio;
compose runtime regions and regenerate one stamp rather than
stacking stamped patches.

All 10 focused tests and their race runs passed, including
full and delta restore, canonical export, damaged packed base
checks, writer failure and the 65,536-key map handoff. Exact
reapply, unchanged producer closure and Linux amd64/arm64
builds passed. No fresh full root-suite rerun.
