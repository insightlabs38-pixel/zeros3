# MA3331: Bound precise history-purge scratch by removed candidates

Use direct matching when one digest was removed and index only
retired candidates for clearly sparse removals. Dense fallback
keeps the original map of current and retained manifests.
Preserve zero-digest wholesale purge, current lookup failure,
duplicates, purge ordering, namespace and all durable operations.

Verify a 160-version real archive with four removals and exact
reopen, independent membership matrix, history snapshots and served
cache, both Linux builds and inverse. The MA3326 reduction measures
retirement membership work, not the whole operation.
