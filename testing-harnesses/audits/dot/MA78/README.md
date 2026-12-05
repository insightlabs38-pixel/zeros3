# MA78: stop redoing verified numeric reads

**Verdict: EFFECTIVE.** Tested on closed DF40
`71441eebdf2d614abc7c912fd19a150460d65c1b`, contiguous lines 112661–114297.
Retain the [combined patch](patches/integrated.patch) and independent
variants. The production source and file format are unchanged on this branch.

| Path | Qualified observation |
|---|---|
| Coalesce overlapping base-window loads | Eight-worker authenticated native decode with 4,096-word target windows and 65,536-word base windows: 18 → 4 encoded base reads, **1,661,278 → 368,807 B**, same model SHA. Paired in-memory same layout: about 9.10 → 7.52 ms and 8.36 → 6.52 MB allocated; wall results overlap. |
| Coalesce through two actual dependency levels | At a 64 KiB cache, well below one raw 128 KiB root window, eight workers went from 49 root + 49 middle reads to **8 + 8**. At 2 MiB, 16 + 37 fell to 4 + 8. Serial counts and all six file digests match. This is in-flight work sharing, not an enlarged cache. |
| Resolver / importance-vector lookups | A deliberately held first lookup caused 16 resolver and 16 importance lookups in stock; each became one. Dedicated checks cover cancellation by either a leader or waiter and retry after an ordinary local I/O error. |
| Reorder a row-interleaved source with contiguous gathers | Four heads on a 512-row mock shape needs eight rather than 512 reads. Real 16-head packed read: **1,543,545 → 570,776 packed bytes**, 13 → 2 pack reads, exact row order. The selected cycle permutation adds only a row of scratch and a small membership array. |
| Reuse verified direct-range windows within one authority body | Twenty-four same-window requests read the numeric record **24 → 1** times (554,808 → 23,117 B). The 12-position wide trace also fell 24 → 4 record reads. The underlying verified CAS-piece traffic remained the same in both warm fixtures. Cap retained windows by 4 MiB per direct body and keep resolver/gap state request-local. |
| Reserve writer scratch and append factors directly | In a 16,384-window directory-only panel, no-factor allocation fell **1,537,440 → 352,256 B**, and 26 → 1 allocations. The with-factor panel fell 2.14 → 0.79 MB. Directory bytes and full archive digests stay identical. |

Cache and flight identities use immutable object/window identifiers, plus
depth for scheduling of nested windows. Waiters only share verified byte
results. They can cancel independently, and only a leader-specific
cancellation or deadline lets a live waiter retry. Nested window work
descends strictly in depth, so a waiter cannot create a cycle at the
same scheduling key. Ordinary failures are not kept as negative entries.

Timing and allocation are local controlled runs. Pack bytes are actual
read requests to the pack layer, not OS disk misses. The overlapping test
uses a small deterministic read delay to expose cold fan-in; a separate
paired CPU/allocator run does not use delay. No physical storage saving
is claimed from exact unchanged archive bytes.

[Reproduction](REPRO.md) · [Next](NEXT.md) ·
[Native packed tests](raw/final-integrated.txt) ·
[Nested receipts](raw/nested-integrated.txt) · [Wide body reads](raw/wide-integrated.txt) · [Timings](raw/medians.tsv)
