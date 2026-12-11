# DF71/72 deferred-compression screening handoff

Base `7f46a23d99a45afe261c205eeb7067023cfeaf32`. Audit artifacts only; independent of the manifest layout and writer staging experiments.

- **Standalone memory fix:** [MA1424](../MA1424/RESULT.md) creates the compressor only on the first successful sample read. It passed targeted normal, race, recovery and Linux builds. Memo-only allocation fell from the prior ~749 KB observation to 576 bytes per screen in the clean qualification. It does not change the stale-cache behavior.
- **Observed selection problem:** [MA1421](../MA1421/RESULT.md) found admissions that changed when live membership changed under the same immutable pack ID. Nine controlled examples kept aggregate live geometry equal. [MA1422](../MA1422/RESULT.md) showed actual differences after history prune, with locked cached/fresh comparisons and complete retained-data verification. The fresh stochastic sample is a reference, not a global optimum.
- **Plain full-index validation is expensive:** [MA1423](../MA1423/RESULT.md) produced fresh-equivalent exact decisions using pack-index membership bits, but unchanged dense candidates reread hundreds of KB of index rows on every hit. It is a correctness control, not a proposed default.

Future candidates must account for every relevant physical copy, not only primary locator counts, and preserve bounded progress under the 4 MiB per-pass sample budget. A fallback that refreshes the same first packs indefinitely is not sufficient. None of these observations justifies dropping any verification or changing server defaults.

- **No blanket fallback:** [MA1425](../MA1425/RESULT.md) did not establish the graph/usage-delta witness after the real prune transition. [MA1427](../MA1427/RESULT.md) showed persistent starvation after repeatedly clearing all partial entries in fixed enumeration.
- **Scoped candidate under test:** [MA1428](../MA1428/RESULT.md) matches fresh decisions after actual history prunes, and keeps samples made against an older mark stamped old. [MA1429](../MA1429/RESULT.md) restores coverage under repeated prunes by resuming the first budget-deferred pack next time, without changing the output order. This does not reduce the repeated-sample cost or cover every other liveness transition. Native normal/race/recovery qualification of a combined clean patch is separate.
