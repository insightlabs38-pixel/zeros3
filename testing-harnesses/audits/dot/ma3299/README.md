# MA3299: Skip empty session clones at online T0

The online epoch's two upload consumers only iterate parts. Empty
sessions stay live and visible but have no captured part to retain.
The trial skips their copies inside T0 only. It preserves immutable
parts of already populated sessions and leaves journal collection,
regular reachability, visibility, expiry and layout alone.

Normal and race each matched both control/candidate signed cuts:
an older part stayed live in the captured epoch after signed abort;
a later first part was included through journal reconciliation.
The later ETag and all 33 remaining sessions survived close/reopen.

Median over four A/B/A captures, 32,768 added in-memory sessions
with aliases of a verified part where populated:

| Occupancy | Allocation stock → trial | Capture stock / trial / stock |
|---|---:|---:|
| No added populated sessions | 3.94 → 0.274 MB | 1.78 / 0.43 / 1.68 ms |
| One in seven populated | 4.84 → 1.70 MB | 2.45 / 1.47 / 2.62 ms |
| All populated | 10.24 → 10.24 MB | 8.68 / 8.38 / 9.03 ms |

Dense timing was mixed in individual rounds. These are capture
costs, not end-to-end signed writer tails. MA3301 adds a post-journal
pin test and qualifies the clean optional stamp.
[Ordinary](raw/focus.log) · [Race](raw/race.log)
