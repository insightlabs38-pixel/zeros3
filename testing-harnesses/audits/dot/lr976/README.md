# LR976: reusable exponent tables are not portable by dtype alone

[NeuralZip](https://arxiv.org/pdf/2610.09916), October 2026, makes table setup reusable and separates sharing from tuple packing. Its per-tensor/per-chunk ablation suggests comparing chronology, semantic role, and metadata independently. [Brevis](https://arxiv.org/html/2608.02162v1), August 2026, prices complete serialized programs and finds sharply diminishing returns to larger search on its reported ablation. That motivates a small fixed set of exact-price candidates, not importing its search. [The Price of Random Access](https://arxiv.org/html/2609.16731v1), September 2026, measures the storage cost of independent blocks. Its single-corpus figure is not a forecast for ZeroS3, where authenticated records, packs and retained history matter.

Read 36 hash-checked half-MiB row samples from the MA4106/MA4118 immutable public manifests: four checkpoints, three roles and three families. Earliest step per family is training; all three later steps are holdouts. Compare independent canonical Huffman per window, one frozen table per role, one frozen table per family, and the other F32 family's frozen table. This is scalar Huffman, **not NeuralZip**: no clustering, tuple packing, GPU, engine change or speed claim. The raw escape is exact and tests include an unseen-symbol vector. The screen materializes and decodes 99 real holdout blocks plus that vector, and uses exact counts and byte rounding for all 81 aggregate holdout rows. All includes one mode byte per block. Dynamic charges explicit symbol and length per entry; frozen charges each table once across a family's nine later slices. Identical address metadata and non-exponent bits are excluded, so these are **exponent lane bytes only**, not file sizes or optimized storage savings.

16 KiB input windows, all later samples totaled per family:

| Family | Independent | Frozen per role | Frozen family | Other F32 family |
|---|---:|---:|---:|---:|
| OLMo base F32 | 406,315 | 447,115 | 565,610 | 790,220 |
| Pythia F32 | 399,254 | 393,073 | 395,984 | 517,789 |
| Smol BF16 | 818,034 | 831,265 | 837,762 | n/a |

At 16 KiB, frozen per role costs 10.0% more exponent bytes for OLMo, lowers Pythia 1.5%, and costs 1.6% more for Smol. Cross-F32 transfer costs 94.5% more for OLMo and 29.7% more for Pythia. For OLMo the three attention holdouts are each 34% larger with the role table while the embedding and MLP bins each shrink; only three attention symbols total needed the escape, so rate loss cannot be explained by missing symbols alone. At 256 KiB the frozen-vs-independent gap changes to +2.4%, -0.2%, and +3.0%; other-F32 OLMo gets worse because the raw fallback can no longer rescue small regions individually.

Retain as evidence against blind family/dtype reuse. Next: compare actual complete frame bytes to current-style raw plane compression, use chronological refresh and selective per-window reuse with a byte-dollar limit, and charge retrieval/retention of old table dependencies before proposing a native change. No adoption.

Reproduce after restoring the two pinned data folders: `python3 lr976/screen.py >lr976/observations.json 2>lr976/summary.log`.
