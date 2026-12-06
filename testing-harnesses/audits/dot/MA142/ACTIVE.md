# MA142 active: reuse already-owned readers in tier copy proof

Both parallel loops in carryLivePacksOnce already allocate a private packHandles for each worker; only the non-placement case reuses it. Destination checking opens/closes on every packed candidate. A separate serial rebalance loop validates redundant loose records with the same open-per-record helper. Test these independently; preserve ordinary local/remote record validation, tier and skip checks, SHA-256, original error precedence and hot-only loose fallback. Never reuse a handle across a changing pack snapshot or beyond its proof loop.

The trace harness counts actual engine openPackMode calls and has an optional no-counter timing lane. It uses real packed bodies (one/grouped/alternating; warm and cold-local), corruption fallback, skip and reload tests. Native rebalance and fail-closed proof comparisons follow. No change to proof or storage formats.
