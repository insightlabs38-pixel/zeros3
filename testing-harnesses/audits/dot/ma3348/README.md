# MA3348: exact DF103 bounded archive prefetch candidate

Standalone engine `0f0204fd4587ed8176177fe1d442c9736f7def93`.
This patch resolves the invariant request endpoint once and
chooses at most eight already eligible independent decode jobs.
A lone job no longer starts a discarded speculative payload
read. No coalescing, disk format, decode limit or error change.

Six ordinary and race groups passed: native ranged/whole read,
cache-hit singleton, EOF, primed/residual/dynamic controls,
shared-frame proof, producer identity. Both Linux builds and
exact inverse passed. MA3344 measured work reduction in a
local-context experiment; this is semantic qualification.

**Hold unconditional selection for shared caches.** The
[MA3356 scheduling model](../ma3356/README.md) found a window
where the cached state changes while an earlier payload is
being acquired. [MA3357](../ma3357/PLAN.md) prices that case
using real decoded frame publication. Keep this artifact for
reuse; it is not a recommendation to import the entire patch.
