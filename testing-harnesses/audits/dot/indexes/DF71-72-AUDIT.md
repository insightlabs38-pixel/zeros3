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
