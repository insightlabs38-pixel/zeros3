All publisher/author PDFs were downloaded and fully extracted; raw/ records
hashes and page counts. The prototypes are adaptations, not reproductions.
- [WaRP, October 2026](https://arxiv.org/abs/2610.29689), §§3–4, 6–7: plan over total modeled work and largest GET under concurrency; tuned coalescing helps some mixes, while fetched bytes and cross-region cost can rise. LR132 uses a smaller portable bounded cap search and explicit byte prices, no vector search or production pricing.
- [LayoutBench, July 2026](https://arxiv.org/abs/2607.28880), §§2–4: individual objects, indexed sequential packing and columnar packing have different transfer/GET profiles as access selectivity and cache state change.
- [Oasis, August 2026](https://arxiv.org/abs/2608.02268), §§3 and 5: prefetches row groups under flow control and preserves useful output order; its SmartNIC is not assumed here.
- [ACOS, FAST 2026](https://www.usenix.org/conference/fast26/presentation/baron), §§2–3, 5: mixed object sizes and containerized layout motivate testing actual pack boundaries; the paper's production load and reliability architecture differ from ZeroS3.
