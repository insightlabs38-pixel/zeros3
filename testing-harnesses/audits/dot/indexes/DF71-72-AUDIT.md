# Integrated DF71/72: audit evidence and patch choices

Read-only source: `7f46a23d99a45afe261c205eeb7067023cfeaf32`
on research/next. Audit results are isolated on audit/dot.
No product defaults have been changed here.

## Prune

[MA1332](../MA1332/RESULT.md) is the qualified current-base
prune patch. Do not stack it with cumulative DF69/70 variants.
[Reproduction](REPRODUCE-DF69-70-PRUNE.md#integrated-df7172)
uses a detached disposable worktree.
[MA1335](../MA1335/RESULT.md) measures actual compact-manifest
stores on this exact base: 42.50 → 18.62 MB allocated and 39.97 →
26.96 ms on the deep fixture, with exact durable bytes and replay.

## Compression: measured limits and active direction

[MA1333](../MA1333/RESULT.md) distinguishes the 128 KiB per-pack
sampling stop from the firm 4 MiB pass cap. A single 256 KiB
record can be sampled intact; enforcing a 128 KiB per-record
limit would drop a useful classification.
[MA1334](../MA1334/RESULT.md) rules out a small rank-only change.
[MA1336](../MA1336/RESULT.md) reduces peak preparation allocation
with streamed index validation, retaining exact duplicate checks.
[MA1339](../MA1339/RESULT.md) proves why all physically live rows
cannot be replaced blindly by the primary-byte count.
[MA1341](../MA1341/RESULT.md) shows a 65–79% allocation reduction
in two real dense raw packs, with exact decisions.
[MA1342](../MA1342/RESULT.md) verifies that attempted eviction
left pages resident, so there is no cold-device claim.

[LR466](../LR466/RESULT.md) found existing 32 KiB blocks shorten
some isolated small engine reads at the cost of packing and full
spans. [LR467](../LR467/RESULT.md) tested the signed curl and jq
holdouts: no tail improvement, so keep the codec default unchanged.

## Qualified sampler and scoped pricing correction

[MA1345](../MA1345/RESULT.md) is the qualified one-pass sampler
engine patch on this base, independent of the prune patch. It
affects only fully live dense raw packs. The underlying
[V1/V2 store experiment](../MA1344/RESULT.md) reduced allocations
44–50% with exact probe results and no second index pass.
[MA1349](../MA1349/RESULT.md) did not justify moving the common
small-index path behind a callback.

[MA1346](../MA1346/RESULT.md) and [MA1350](../MA1350/RESULT.md)
show the difference between sampling every physically live row
and pricing only primary-copy carry. [MA1348](../MA1348/RESULT.md)
confirmed actual below-threshold reclaim after copying 333 KB.
[MA1351](../MA1351/RESULT.md) shows the scope: ordinary repack can
reuse a verified copy in another tier whereas explicit placement
does not. Keep those policies separate.

[MA1352](../MA1352/RESULT.md) is the qualified ordinary offline
repack price correction. It has a cumulative DF71/72 patch
(including MA1345), or the additive patch to exact MA1345.
Use one form, not both. The online/placement and general
recompression samplers remain unchanged. This stack is separate
from the [MA1332 prune port](../MA1332/RESULT.md).

## LIST and manifest decoding

[MA1360](../MA1360/RESULT.md) is the independently qualified LIST
order patch for explicitly small descriptor caches. It requires
persistent page churn, not just a scattered beginning, and keeps
all output/error order unchanged. [MA1357](../MA1357/RESULT.md)
measures the signed descriptor-stress case; [MA1359](../MA1359/RESULT.md)
checks exact pages while maintenance swaps and retires packs.

[MA1362](../MA1362/RESULT.md) rules out fused full-reference ZMF4
decoding as a robust improvement after controlling GC.
[MA1365](../MA1365/RESULT.md) finds a separate reduction in signed
LIST allocation by borrowing a checked raw manifest buffer on
mostly raw pages. This is an independently guarded candidate
under qualification, not part of the MA1360 patch.
