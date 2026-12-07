# MA445: let retained history reference the same key's newest raw archive

Under the newest-order policy, the existing compiled candidate builder searches earlier bases. If the newest version is the protected raw survivor, that leaves old same-key history unable to use it as a compiled basis. This patch tries one such basis per historical target, only when compiled transforms and a positive survivor weight are explicitly requested and the newest source has no authority record. It keeps the bucket/key boundary and the existing compiled memory limit, does not extend a recursive delta, and changes neither defaults nor wire. Existing policy-off controls and configured research basis overrides have their old behavior.

| Original release pair, chronological same-key PUTs | Baseline total B | Patched total B | Baseline/patched old CDC pieces |
|---|---:|---:|---:|
| Lua with history retained | 876,544 | 569,344 | 5 / 0 |
| nginx with history retained | 2,928,640 | 1,712,128 | 21 / 0 |
| Lua after history prune | 499,712 | 503,808 | 0 / 0 |
| nginx after history prune | 1,642,496 | 1,646,592 | 0 / 0 |

The candidate actually selected the relative recipe for the older object in both families, using the newer CDC bytes. Historical full output and live whole/range reads were exact, including after reopening and real same-key prune. Packs were identical after prune; the patched store retained one additional 4 KiB of non-pack allocation. On these diagnostic runs the optimizer expanded 6 to 9 encodes, with elapsed report values 0.68→0.86 s and 3.00→4.08 s. Do not generalize those timings or the size win past these histories. The alternative helps coexistence, not final survivor size against stock newest policy.

Native exact A/B and four focused optimizer/compiled-repair controls passed. The patch applies cleanly and recreates the exact tested source, see manifest. **Promising under the explicit policy, not yet selected into the cumulative overlay.** Run held-out inputs, repeated optimizer cost and race/static checks before recommending use. The branch does not add CLI arguments.

Reproduce on the selected MA443 overlay, with the LR222 helper and exact releases available. Before the patch: `LR222_INPUT=… go test -count=1 -run '^TestMA445HeldNewestCompiledBasis$' -v`. After applying: add `MA445_CANDIDATE=1`. To reproduce the candidate qualification use the matched-candidate test names in evidence.
