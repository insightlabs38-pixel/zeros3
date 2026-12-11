# MA1552: cheaper remote prefetch planning with the same intervals

**Qualified standalone** on DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`,
blob `6eacd949501922ae8a80a1a84cfdabaf6434440a`.
Apply `remote-prefetch-span-planning-df7172.patch` with zero fuzz.

Check whether a chunk is partial before asking its sidecar for span
geometry. Whole-record planning used to discard that computed answer.
Also fold touching/overlapping intervals for the same member as they
are added. All original gap, budget, cache and fetch limits still
run. Demand and verification are unchanged; discarded geometry
lookups no longer refresh sidecar-cache recency.

[MA1551](../MA1551/RESULT.md) measured 17–19% fewer allocated bytes
and 21–27% lower paired median wall in two native whole-object
planning fixtures. Partial queries still do the same table work.
Those timings are for planning shadow, not end-to-end throughput.

Qualification: 896 normalized-union controls, seven normal and six
race tests, including actual signed whole and partial reads across
real bundles, 60 additional signed offload/reopen ranges in each
mode, remote recall/collect and blocked/raw spans. Source-seal
check and both Linux builds passed; producer digests unchanged.
