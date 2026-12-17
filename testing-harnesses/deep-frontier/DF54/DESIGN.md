# DF54 design

## D54-D2 · A family-scoped slice is never a complete pass for plan-cache eviction
`rgPlanCache.finish(complete)` evicts, after a *complete* pass, every entry the pass did not use: a whole-store
pass looks up every live content's analysis, so an unused entry belongs to pruned contents or stale policy.
DF27 added family-scoped slices (`pol.scopes`, with Bucket and Prefix unset) to the online scheduler, and
`AuthorityOptimize` decided completeness from Bucket, Prefix, MaxTargets and deferral only. A converged scoped
slice was therefore "complete" and deleted every other family's live features, shortlists, estimates and
options. In the online lifecycle each epoch began with such a slice, and the next slice recomputed the whole
store's analysis (feature hits 0 of 371-431 at every epoch start in raw/dev). Fix: `len(pol.scopes) == 0` is
part of completeness (zeros3.go, `g.pc.finish`). Scoped slices keep the existing scoped rule (evict down to the
budget less refused bytes, LRU; `room` evicts lower-ranked unused entries when full).

## D54-D3 · Whole-store sweep after a pass that removed contents
With D2 alone, entries of pruned or deleted contents would survive until LRU pressure (256 MiB budget) or a
restart. `maintRunner.passWith` now calls `optSched.sweepDue()` when the pass deleted manifests or authority
bodies: the whole store becomes due after the settle time, and that slice is a complete pass that evicts the
entries it did not use, i.e. those of removed contents. Warm, the sweep costs a lookup per live content (raw/dev:
the sweeps replaced the epoch's family slices at equal CPU and evicted 109 and 75 dead entries). Stores without
removals never sweep. A pass that collects authority bodies an optimizer slice replaced also counts (the
counters do not tell a pruned content from a replaced representation); that sweep is a warm lookup pass and also
evicts entries for superseded base lists. `GET /_zeros3/v1/maintenance` reports `optimize.sweeps`.

## Contracts kept
- Plan-cache entries hold digests, lengths, sketches and layout only, no payload; a hit is never proof:
  publication still re-proves every record (`authProveContext`), reads verify digests.
- No format, retention, deletion, authority, remote or read-path change. Producer kinds unchanged
  (`rgProducerSums` identical; only `rgProducerSource` regenerated), so DF53 plan caches stay valid on upgrade.
- Lifecycle of plan-cache entries: written by passes within the budget; evicted by complete whole-store passes
  (now also scheduled after removals), LRU by the budget, trimmed by the space gate before any payload refusal,
  wholesale by deleting `plan-cache/` (disposable).

## Considered and not adopted
- D54-D1 overlap of the whole-read digest with the next piece (code/negative): 5-8% on the worst objects;
  the critical path is base reconstruction of depth-2 reverse-delta chains, not the final digest.
- Warm (base-major) verification and DF53 predicted trials under the online work budget (H54-1): unbounded
  slices did not lower per-epoch CPU (108 vs 129 CPU-s over epochs 2-4, within noise) and raised peak RSS to 1.27 GB.
