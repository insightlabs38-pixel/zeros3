# MA2795: reuse exact batched fingerprint spans, no default selection

Native batched lookup already computes each run's fingerprint span;
on positive spans it currently recomputes it in the per-key lookup.
Pass the original bounds to a shared row scanner. All row reads,
CRC, binding, ordering, and existing fallback behavior remain.
Separate diagnostic on the real archive cohort: 63,794 recomputed
spans become 63,794 reused bounds, no rows skipped. No trace
atomics in the timed comparison.

Across 4,718,592 batched requests on fixed large and archive stores,
paired stock and reuse descriptors and positive row counts matched
their individual lookups. Both native corpora also passed actual
payload reads; physical input hashes were unchanged.

Archive at 30% hits measured 0.853× paired batch CPU, six wins,
but its unaffected single-lookup control measured 0.797×. Large
30%/100% measured 0.984/0.981×; large miss-only batch control
measured 1.221× (five losses), including one noisy outlier. Thus
the structural saving is real but the performance comparison does
not pass. Preserve the diagnostic, not a production recommendation.
