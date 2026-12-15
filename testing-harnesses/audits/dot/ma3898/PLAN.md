# MA3898: two entries under one verified-byte request cap
MA3878's one context-wide slot shares across bases with equal digest
but discards alternating disjoint data. Test two recency slots under
one combined 256 KiB capacity. Keep authenticated digest identity and
the existing declared-length check when either slot hits. No reuse of
descriptors or locators, no global admission. Compare per-base and
one/two shared slots on two-way shared/disjoint and three-way disjoint
controls. Three-way is a deliberate churn witness, not prevalence.
