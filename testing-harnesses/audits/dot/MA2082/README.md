# MA2082: measure live heap in the constrained framed-object case
Use the real MA2077 512-frame test envelope and real local admit/evict
path. In the same binary, toggle the old compressed payload estimate
vs new decoded-capacity charge. Three alternating pairs; collect twice
around each live-heap snapshot while explicitly keeping the input
and body live. Native full decode of the target stays exact.

`runtime.MemStats.HeapAlloc` rose by 27,398,184 B median (512 retained
frames) with the old charge, versus 9,317,864 B (174 frames) with the
corrected charge, around 66% less. Allocations during the single sweep
were virtually unchanged: this is lower **retention**, not fewer decode
allocations. At baseline the body charged 4.32 MB; after the fix it
charged 8.37 MB. The heap still includes overhead outside the logical
budget, and neither figure is whole-process RSS. This stressed fixture
is not representative of small everyday signed reads. See MA2080 and
MA2081 for ordinary signed controls and wide reverse-repeat tradeoffs.
