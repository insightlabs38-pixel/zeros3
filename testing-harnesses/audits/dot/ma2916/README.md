# MA2916 · Read only the newly appended authority suffix

With one real ext4 writer and two independent, already-indexed
reader handles, compare peer refresh after each of 448 single
record updates to a mostly full current group. Tail input fell
from about 60 MB to 6,144 bytes per 64-refresh batch, roughly
0.94 MB→96 B per update. Paired median CPU/wall were 0.0248×/
0.0258× (7/7). Allocation fell from about 136 MB to 89 KB per
batch. This is peer refresh work and bytes delivered by the file
API, not overall request throughput or media traffic.

Both readers held identical current and historical locations
through a true group rollover and all 128 signed reads matched.
The window test checks absolute offsets, sealed end, and
incomplete/ordinary gap handling. Previously indexed prefixes are
not re-read incidentally; integrity checks on read or Verify remain.

[MA2919](../ma2919/PLAN.md) qualifies a single-parser patch with
actual signed-triggered reads, observed torn-tail and truncation
transitions, cross-process tests, race and Linux builds.
