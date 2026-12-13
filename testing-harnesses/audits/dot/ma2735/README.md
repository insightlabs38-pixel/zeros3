# MA2735: one locator-table pass for large online retirement swaps

Stock scans all current pack descriptors for every retiring identity,
under both publication and retirement locks. Candidate retains the
stock small-pass path and scans once for large cohorts. It uses
current tier/ID, not carry-time locator numbers, and honors both
canceled retirements and already-invisible rows. No pin, lease,
publication, verification, or unlink rule changed.

All 700 finite randomized transitions produced identical gone
bitmaps and retirement state, including old indices, duplicate IDs
and unrelated pending jobs. A native online pass retired 66 of 74
original pack rows, then reopened and deep-verified all 24 retained
objects. That and six ordinary pin, late PUT, reader and retirement
controls passed focused and race runs.

| Locator rows / retiring requests | Stock | One scan |
|---|---:|---:|
| 4,096 / 16 | 174 µs | 127 µs |
| 32,768 / 256 | 38.4 ms | 0.98 ms |
| 65,536 / 2,048 | 662 ms | 2.84 ms |

These are four-run medians of isolated lock bookkeeping, not whole
maintenance or signed-request p99. At the largest scale the candidate
uses roughly 149 KB more temporary allocation for the active key set.
The tested patch is reusable and unstamped against the exact owner base,
not part of the rejected four-patch pack bundle.
