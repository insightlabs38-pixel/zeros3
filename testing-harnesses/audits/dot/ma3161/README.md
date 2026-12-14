# MA3161 — standalone worker-local physical scrub buffers

Exact DF95/96 owner `f116e8feb7e5f94ae39034b7d017d6f2b774aee7`;
restamped candidate `c65ac4fbd400dcafb76d12894c6253361a3ce0ee`.
A scrub worker reuses its bounded raw and decoded buffers across pack
jobs rather than allocating them anew for every pack. Only the scrub
path supplies this scratch. It stays private to one worker and is not
lent to any accept callback. Cursor, signed transport, disk format,
index, stored/logical hash checks and error classification remain unchanged.

The original MA3152 allocation result (80–94% less on small/mixed,
15–19% on large fixtures) was reproduced in the paired controls.
Nine focused and race groups each include 54 exact allocation captures,
signed individual and bundled origin bytes, physical repair, recall
and cut/resume. Exact zero-fuzz reapply, producer identity, and both
Linux builds complete the standalone gate. No RSS or throughput claim.
Do not stack this over other independently stamped patches.
