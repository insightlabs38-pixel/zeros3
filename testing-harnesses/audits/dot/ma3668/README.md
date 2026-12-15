# MA3668: bounded scratch for whole ZIP replay

Compare two stock arms, per-entry ring reuse alone, feed
buffer reuse alone, and both together. Borrowed buffers are
exclusive to an entry and bounded within the same read;
maximum retained ring/feed scratch 640 KiB at four workers.
No other request sees it and every exposed plaintext byte
was filled in the current stream.

| Whole archive | Stock allocation | Both buffers | Both vs stock elapsed |
|---|---:|---:|---:|
| Pydantic Core, 9 small/2 large entries | 42.7 MB | 41.9 MB | 553 vs 569–594 ms (5/5) |
| SQLGlot, 88 small/3 large entries | 21.7–22.1 MB | 15.6 MB | 79 vs 82–83 ms (4/5) |
| Native mixed, 24 small/11 large entries | 40.2 MB | 39.0 MB | 119 vs 137–151 ms (4/5) |

Whole and interior bytes plus existing stored/learned
integrity controls were exact throughout ordinary and race.
The first compile correctly caught a historical internal
caller; the original scratch-free entry point is preserved.
Interior range timing was mixed or unchanged. MA3690 tests
the narrower whole-only scope, not treating these as signed
throughput or archive compression savings.
