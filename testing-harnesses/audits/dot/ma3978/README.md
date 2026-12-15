# MA3978: conditional large-extent bypass under a fixed request cap

The native experimental arm leaves an extent >128 KiB uncached
only when admitting it would displace the existing smaller set
of at least two entries. No changed source proof, declared
length, or 256 KiB aggregate request-cap accounting. Signed full
and clipped descendant bytes all exact without fallback.

| Four-frame controlled pressure | Stop/skip fetched | Bypass fetched | Per-base fetched |
|---|---:|---:|---:|
| Four extents | 1,805,192 B | 1,152,431 B | 451,298 B |
| Five extents, varied offset | 1,778,006 B | 1,209,316 B | 552,602 B |
| Reordered heterogeneous bases | 1,776,448 B | 1,172,893 B | 444,112 B |

Three wins and nine ties, normal and race agree. Single-frame,
fits-in-budget and repeated large-only controls tied. Retained
bytes stayed within cap. The bypass reduces about 32–36% fetch
versus the bounded controls in the pressure cases, but those
still fetch considerably more than the larger per-base cache.
This tests actual signed generated recipes, not public-corpus
prevalence, wall time, or concurrency. Keep off default pending
independent shapes and memory-pressure timing.
