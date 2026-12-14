# MA3282: Count verified remote spans, not just concurrent attempts, for promotion

The real signed MA3275 fixture showed a cohort can defeat exact-range
hedge grouping before reaching the scheduler: the second partial
read records a repeat while the first is still waiting, switches to
full-chunk read and expands the pending wire shape. Consider recording
a successful verified remote span at completion rather than marking
the cache door before the attempt. Preserve sequential promotion,
authority/local paths, page ownership, lookup integrity, and actual
wire authentication. No cache config or format change.

Compare the already qualified same-range sharing build against the
trial on the same real sealed/offloaded packs, signed origin and
client, and physical-span and default-chunk-cache controls.
Require sequential warm read to still take the full-chunk path after
the cohort finishes. Keep default held until distinct-range and
cancellation/latency effects are measured.
