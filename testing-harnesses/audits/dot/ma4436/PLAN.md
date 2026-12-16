# MA4436: compose independent placement optimizations once
Require both standalone clean patches and the active-flip differential.
Rebuild from pristine DF117/118 with a single producer stamp, not stacked
published patch hunks. Compare clean integrated selection against the
actual original ordering, classifier and dirty-set functions. Check quiet
class and order reuse, active dirty flips, append, whole policy invalidation,
exact signed bytes, race, Linux amd64/arm64, and exact inverse. Preserve
the standalone terms for users whose workload selects only one arm.
