# MA2661: opt-in source projections for mostly unchanged replication

End-to-end successor to the read-only MA2659 probe. On the sealed MA2658
base, an experimental internal config flag (not CLI exposed and off by
default) requests source identity plus exact chunk count, only when the
source advertises the capability and replication allows unchanged skips.
Changed keys get a second full-describe request; version, publication,
identity and chunk count must match the first observation. A positive
`fitting_prefix` is mapped from the changed subset to the original window.
A legacy peer uses the unchanged full-source path.

| Signed CMake lane, 20 objects | Source response body, stock → trial | Source describe calls |
|---|---:|---:|
| All unchanged | 335,712 → 9,326 B | 1 → 1 |
| 5 changed | 336,550 → 98,417 B | 1 → 2 |
| All changed | 336,550 → 345,876 B | 1 → 2 |

Stable runs produced exactly the baseline logical/chunk/reuse counters,
destination bytes and history. The mixed and changed lanes transferred
553,655 payload bytes in both modes; the table measures source describe
bodies only. A change between source observations refused just that row.
The test also checks an empty file, legacy capability fallback, and
subset-prefix mapping. No change to pack/manifest format or defaults.

Keep this experimental: the extra wave is a real cost on change-heavy or
high-RTT paths. Existing namespace `-incremental` can avoid per-object
describe entirely for equal roots; compare its cold build and steady
reruns before proposing more protocol surface. An incremental comparator
is staged independently, not part of the receipts in this commit.

Base MA2658 `344741835c6bc6940fc14c92275758a88a195155`; pre-stamp
candidate `db31959829c746ffd8a70ae2d9c7e9ac71b6641b`. Apply only as
an independent experiment. Focused and targeted race commands and
fixture digest are included; no whole-suite or cross-platform claim.
