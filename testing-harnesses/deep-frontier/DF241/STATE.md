# DF241 state

- Status: **active**. Contributor slot 2 of group DF240-DF243; DF243 integrates, qualifies and publishes.
- Owner token: df241-d9f160b7c88e. Lease expires 2027-01-01T00:25:21Z (renew every 45-60 min).
- Baseline pin: research/next 04a606878c3af11953cc58790b31e7f6a3842b97 (DF236_COMPLETE DF237_COMPLETE DF238_COMPLETE DF239_COMPLETE
  DF236_DF237_DF238_DF239_INTEGRATED, all leases released). Verified with git ls-remote 2026-12-31T22:0xZ.
- Predecessor slot DF237: DF237_READY 17601a72, lease released, published at the pin. No recovery needed.
- Supplementary (owner's message): S3 lifecycle Transition into native tier policy; lifecycle for historical tree/volume generations;
  policy retention respecting workspace, artifact, consumer and derived-state dependencies.
- Cost map (pin): generations of trees, volumes and record collections end only by count (`tree|volume|records retain -keep N`,
  `sync -keep`), one root at a time, nothing by age, nothing carried out by the store; S3 objects have rules (DF203, 16zs2) but
  Transition is refused (501), and the tier policy (13f) has no age. What a retain would free is unknown before it runs; holds
  (captures, capsules, derivations, branch bases, pools, readers/views) are applied silently: nothing reports what stays and why.
  Capture prune keeps capsule parents but not the capture a live workspace forked from (to confirm by test).
- Compared: (a) generation lifecycle rules across root types with exact plans and verified application (selected);
  (b) availability/service-class admission (budgets DF186 hold bytes, not service; no evidence of a residual users hit);
  (c) staged migration between tiers/stores (DF183 handoff, DF200 tier moves, DF235 recovery plans already cover most).
- Selected scope (section 16zs4): rules for generations (kind tree|volume|records, by root, owner or all; expire after N days as
  noncurrent, keep newer K, history tier after D days), stored durably beside the store, carried out by `serve` at midnights UTC
  as DF203's pass, and by `lifecycle -generations plan|run|status` offline/online. A plan names every generation that goes, every
  one that stays and why (capture, capsule, derivation, branch base, workspace base, pool, view/reader), its exact exclusive bytes
  (usage scan with per-generation owners), and preconditions (commitments, rules digest); run -plan applies only what still holds,
  bounded (-max) and restartable. S3 Transition / NoncurrentVersionTransition map storage classes to tiers through an age-aware
  tier resolver (same mechanism serves generation transitions); listings and HEAD report the class.
- Invariant: nothing a hold names is removed; a generation goes only if the rule in force at its commit says so; plan bytes =
  what gc+repack then release (measured); predictions are labelled as such.
- Seams: DF243 integrates; DF240 (physical execution) and DF242 (Iceberg) touch no shared function here so far.
