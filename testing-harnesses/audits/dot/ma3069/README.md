# MA3069 · LIST first-seek critical section

The prototype captures the same immutable overlay blocks and acquires the
same generation reference under Store.mu; it constructs the existing
iterator afterward. At a deterministic barrier the stock LIST still held
Store.mu; the candidate let a real PUT, DeleteObject and namespace
consolidation complete. The suspended LIST returned the exact old view,
and the subsequent LIST observed the changed keys. Eighteen signed
status/XML reads were exact across both variants and the stock control.

Over six paired 600-request trials per arm, median measured lock hold fell
from 13.31 µs to 0.103 µs with namespace page-cache admission disabled,
and from 0.879 to 0.115 µs with it enabled. The same 613 uncached or five
warm-up page reads occurred per arm. This was not cold physical disk:
the OS page cache could serve the unchanged read/validation work.
Warm overall method timings were noisy and slower in the prototype’s
median; the independent A/A arm was also substantially slower.
No default or concurrent PUT latency claim. MA3072 tests the candidate
and same-path A/A with genuine overlapping signed LIST and PUT.
