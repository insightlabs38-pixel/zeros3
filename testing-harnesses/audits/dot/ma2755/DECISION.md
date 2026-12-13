# Composition holdout on real authority objects

Compose only independently qualified append buffers, compact survivor
buffers, and all-live full-group guard. Exclude singleton/visibility/
sorting experiments. Generate fixtures with the owner engine once,
then replay from equivalent frozen copies: a local-history family and
real versioned libarchive members. Prune source metadata and run
three online GC passes, measuring report and group bytes separately
from wall/CPU/allocations. Require every retained whole object,
a checked range, and deep verification after reopen. Do not require
identical group filenames: avoiding a redundant rewrite intentionally
changes those sequence names. Disclose layout/footprint or runtime
tradeoffs rather than aggregating separate benchmark percentages.

Use six alternating exact-owner/composite pairs per family. If any
lane loses five out of six with median CPU >5% or elapsed >8%, keep
standalone results rather than recommending the bundle. Preserve all
retained checks even in a timing miss; state the output bytes, copies
and the grouping defaults tested. Do not integrate to the owner branch.

Fixture calibration: the first 40 release members admitted 81
authority records but sealed only three groups, below the existing
four-group coverage threshold. The release path now samples up to
72 common members (at least 60 required), leaving the frozen
history fixture and the coverage gate unchanged. Preserve the
original failed setup receipt.
