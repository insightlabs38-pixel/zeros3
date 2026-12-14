# MA3146 — release completed warm-block planning scratch

Current DF95/96 owner `f116e8feb7e5f94ae39034b7d017d6f2b774aee7`;
restamped successor `24faacdddfa21044edc69b4ee5a335164a164590`.
Once every exact option in the warm loop has consumed its trial inputs,
drop the six temporary maps before subsequent representation work.
No changes to selected options, cache ownership, encoding or serving.

MA3136 found 96,208 and 369,152 bytes of raw descriptor references
still reachable in cold curl and CMake release controls; primed controls
held none. The independent MA3146 replay has zero residual descriptor
fields and all eight exact graph comparisons per phase, including the
identical 32/40 warm option hits. Four ordinary and four race groups, exact
zero-fuzz reapply, producer identity, and both Linux builds passed.
This demonstrates release of measured references, not RSS or CPU savings.
