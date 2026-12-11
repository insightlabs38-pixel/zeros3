# MA1328: project the current root digest during prune retirement

On top of qualified MA1327 history projection, the trial uses the
existing validated objectRoot cursor to read the visible manifest
digest, rather than building a full object row. Overlay and frozen
objects retain the same lookup and failed base reads retain the
existing wholesale retirement fallback.

Repeated preparations matched exact survivors, retirement ring,
pending count and ordering. Across seven alternating rounds, the
1,024-key checkpoint used 1,049,320 → 869,096 B per preparation,
with 9,248 → 7,200 allocations and 2.04 → 1.98 ms median.
The improvement is per touched key: the 64-key deep lanes saved
about 11 KB each without a broad CPU claim. Repeated ordinary
frame entries saved 4,224 B with exact outcomes.

This measures preparation, not durable apply or serving bytes.
Preserve the prototype and test a held-out many-key durable case
before selecting another optional engine add-on.
