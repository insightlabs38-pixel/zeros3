# MA2544: defer the whole-object issue ledger until there is an issue

Preserve the original dense indexed storage and deterministic order,
but initialize it only on the first actual reported issue. Each of the
two normal worker phases keeps its existing per-manifest indexing.
Reuse the previously generated 120,000-object MA2498 fixture; do not
rebuild it. Capture a real verified reachability result once and compare
the actual whole-object function in A/A/B order. This allocation window
excludes the common store walk. Official DF87 logical-damage and
after-scan damage equivalence checks cover fail-closed behavior and races.

The 120,000-root native whole-proof method produced identical reports
in all nine arms. Total allocation was 16.128 MB on both controls and
13.244 MB on the candidate (2.883 MB saved). Wall samples overlap;
this is a memory result confined to the proof phase after the common
verified scan. The harness must retain parsed manifests and initialize
the journal status before calling this isolated subpass.

All three focused groups and both race groups passed. The deliberate
logical and late physical-damage reports matched the original behavior.
