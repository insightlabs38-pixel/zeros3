# LR34 exact projected ownership for localized rebase
**PARTIAL: exact and effective in the isolated census; no worthwhile native reduction in the tested store.** Neither saturated counting nor projection is recommended as a default. The patch code, proofs, and negative controls remain reusable.

Read five complete 2026 primary texts (89 pages). The useful constraint: narrow the state needed by a query, not the validated input or the durable ownership model. See SOURCES.md and METHOD.md for details. A saturated snapshot count cannot be used to apply a deletion.

| Isolated or native scope | MA50 baseline → LR34 projection |
|---|---:|
| 65,536 four-ref bodies; sparse requested keys | 25.18 MB → 37.8 KB/census; 28.7 → 9.2 ms locally |
| Same geometry; projected empty | 25.18 MB → 48 B; full validation loop retained |
| Dense output; projection forced only as a negative control | 38.5 → 54.3 ms; guarded native prepass refuses this width |
| Native rebase, ordinary thin fixture | 24.946 → 24.947 MB/op |
| Same rebase with 512 extra rooted pins | 28.279 → 28.190 MB/op (0.32% lower); 28.5 → 29.5 ms local medians |

The wide native fixture has 517 live bodies and needs only 10 projected pieces; the bounded prepass loaded one extra record, and the full original validation scan still ran. Thin and wide real plans and applied receipts match from copies of the same persisted store. Exact standalone oracle: 178 checks and 1,225,846 cap classifications; bounds, cancellation, failure, and retained representation validation included. The ordinary live closure and representation checks remain unchanged, even when projection is empty.

The two 2-second wide profiles put about 35–36% of sampled CPU under anchor-index insertMixed, not ownership. This is direction for a separate exact-anchor investigation, not a proposal to retain unbounded indexes or bypass scope checks. No format, on-disk size, deletion, public default, or protected branch changed.
