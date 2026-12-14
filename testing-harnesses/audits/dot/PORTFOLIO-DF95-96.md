# DF95/96 audit patch selection

All three patch options below apply to engine blob
`f116e8feb7e5f94ae39034b7d017d6f2b774aee7` at `e2a62797`.
Use one producer stamp per target tree. Do not concatenate
these patches or apply them unchanged to DF97/98.

| Option | Evidence and scope |
| --- | --- |
| [Serving portfolio](ma3237/README.md) | 39 focused + 39 race groups and both Linux builds. Snapshot/cache, Copy/Restore proof and multipart selectors/direct XML. Supersedes the smaller combined serving patch. |
| [Maintenance portfolio](ma3251/README.md) | 12 focused + 12 race groups, both Linux builds, exact physical pack and loose checks. J2 grouped expiry and no-observer multipart digest marking. [Separate cancellation receipt](ma3254/README.md) proves 1/16 boundaries. |
| [CLI Stats patch](ma3242/README.md) | Exact registry/current-root bucket union, eight byte-identical CLI reports, four focused/race groups and both builds. [216 fresh-process comparisons](ma3252/README.md) show benefit on larger bucket/prefix scopes, not every scope. |

## Evidence to port, not ready to stack

- [Ordered multipart run](ma3248/README.md) cut allocation by 77%
  on a 65k mixed scan with exact roots and real shared expiry.
  [DF97/98 differential](ma3262/PLAN.md) keeps stock part decoding
  so it can attribute the result independently.
- [Stats scalar reuse](ma3243/README.md) saved 6–7% in the method
  trial but did not clear small-workload timing. The CLI patch
  above does not include it.
- Omit the [large LIST reservation](ma3256/README.md): dense
  scratch fell 81%, but writer tails did not clear the gate.
- Omit a universal [neutral background CLOCK policy](ma3258/README.md):
  the shifted test cut serving misses but drove background
  misses up 13.6×. The default stayed unchanged.

The read-only [DF97/98 owner pin](ma3259/PLAN.md) is separate.
Existing audit artifacts remain on `audit/dot`; no production branch
was changed by these audits.
