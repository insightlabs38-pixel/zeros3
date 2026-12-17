# MA5046: remove path construction without memoizing free space

Extract the exact DF123/124 fit step, tier/path functions and space gate
from the pinned owner. Compare stock, per-call lazy path strings, and
path strings plus fixed three-tier staging totals. Unknown tier tags
keep the original map/path fallback. No admission decision, live disk
reading, mutex, inflight load, report coefficient, order or writer changes.
The only proposed reuse is immutable per-call path text, not a file
descriptor or capacity sample. No upstream patch in this step.

The differential exercises zero through 1,024 rows, live/dead members,
invalid-tier fallback, transient stat errors, changing independent
readings and inflight, auto/disabled/explicit floors, and exact ordered
calls and reports. Benchmark same variants at 1/8/128/4096 across three
tiers against stub and real ext4 Statfs with the normal quarter-floor.
Run ordinary and race controls plus timing and allocation across five repeats.
If actual ext4 time is inconclusive, report allocation separately and
don't extrapolate hot-loop improvements to the whole pass.
