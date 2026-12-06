# MA169: batch queued multipart records without changing J2

**Verdict: retain a qualified preview, not the default.** LR106 found
that one sync per part erased most of the timing benefit of the compact
MA168 format. This independent patch changes when existing frames are
grouped, not their encoding. It remains off by default.

Only already queued consecutive part commits can share a group, with no
timer and hard limits of 16 rows and 256 KiB. Roots, abort, completion,
and other serial mutations remain fences. A part outside the cap uses
the old path. Invalid uploads fail independently; valid siblings append
one group and apply under the reader lock after durability. A singleton
uses the old commit function. Same-part replacements apply in queue order.

| Commit-ready lane | Median syncs, existing → preview | Median elapsed, existing → preview |
|---|---:|---:|
| 32 parts, shaped, first / repeat | 144 → 15 / 18 | 163 → 26 / 159 → 16 ms |
| 8 parts, shaped, first / repeat | 144 → 34 / 34 | 160 → 38 / 159 → 40 ms |
| 1 part writer, shaped, first / repeat | 144 → 144 / 144 | 170 → 170 / 177 → 182 ms |
| 32 mixed, shaped, first / repeat | 108 → 66 / 117 → 73 | 120 → 97 / 125 → 72 ms |

Five rotated trials per cell per run. Native fsync with an added 250 µs
sleep is a separate sensitivity lane, not a disk hardware claim.
At ambient sync the 32-part result varied from 10.14 → 9.02 ms to
7.98 → 8.26 ms. The native mixed preview varied from 3.37 → 1.88 ms
p95 to 1.60 → 5.44 ms; shaped mixed p95 varied from 34.88 → 39.07 ms
to 34.91 → 27.38 ms. Both mixed request types shared the second
ambient regression (~1.57 → 5.53 parts; ~1.61 → 5.30 ms roots).
A concurrent qualification compile was present for the repeat, and
the pure-root control's group counts varied too. Do not attribute
a stable mixed tail benefit or regression yet. Setup ingests, writes,
and seals real recipes before timing; this is not HTTP throughput.

Correctness qualification includes genuine J2 frame proofs, bound
geometry, invalid sibling isolation, serial/abort boundaries,
same-part ordering, rollback and reopen, signed pagination and
complete/GET, and existing J2 fixtures. See raw receipts and TESTING.

The next question is how much delay comes *after* a group is durable
and applied but before its queued requests are released. The dispatcher
closes every waiter only after the entire drained queue.
