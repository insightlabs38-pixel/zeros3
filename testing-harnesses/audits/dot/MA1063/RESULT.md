# MA1063: eliminate transient identity and residual restores

Exact real full ZN7 container and 4 KiB range receipts for two immutable checkpoint pairs and two window sizes, plus a mixed-special-value test of narrowed FP16 and BF16. All original bytes, stats and SHA matched. Independently tested borrowing identity words, applying direct residuals into caller output, and fused widened key residuals.

- Late pair initial all-in encode/verify allocation fell 431→346 MB (small windows) and 410→325 MB (wide), roughly 20%. Borrow-only removes 56.7 MB in both late controls; direct residual output alone removes ~28 MB. Earlier data mostly wasn't residual-coded, so the improvement was small there.
- Mixed wall timing. Races and clean API scope remain MA1066. The borrowed prediction is used read-only and fused output guards exact capacities; no changes in wire, basis choice, or caller authorization.
