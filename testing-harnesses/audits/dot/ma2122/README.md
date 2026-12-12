# MA2122: measure whole sealed-store open on real files

Open eight actual simultaneous shared handles per arm and wait for
sealed-file verification before ending timing. These are fresh
Store instances over warm files, not a cold device or a standalone
hash invocation. Exact surviving objects were read on every handle
after timing. Seven rotated pairs over each real journal panel.

| Panel | Stock per open | Global maximum scratch | Per-worker scratch |
|---|---:|---:|---:|
| Eight short segments | 4,654,077 B | 2,552,454 B | 2,558,841 B |
| One wide, two short | 9,141,520 B | 9,240,041 B | 8,153,758 B |

Per-worker sizing saves about 45% on the small stores and 11% on
the mixed fixture, in all seven allocation pairs for both. CPU
and wall timing remain mixed; no general startup speed claim.
Authenticated seal verification and exact objects are unchanged.
