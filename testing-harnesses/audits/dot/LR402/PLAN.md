# LR402: locality-aware reconstruction inside a verified window

Test whether reordering **independent COPY execution** by base position can reduce page faults without changing any stored bytes. Keep authorization hashes, final decode checksum and target position semantics unchanged. Compare whole-window and per-segment ordering; both retain the existing page-cache capacity. Counter evidence distinguishes logical page bytes from pack/device I/O. Do not reorder signed sparse execution or promote without allocation and native controls.

- [LoopDelta 2025](https://ranger.uta.edu/~jiang/publication/Journals/2025/ACM-ToS%28LoopDelta%29.pdf) explains extra I/O introduced by delta edges; related but solves it earlier by base filtering.
- [FAST 2013 forward assembly](https://www.usenix.org/conference/fast13/technical-sessions/presentation/lillibridge) motivates scheduling outstanding required chunks, rather than treating every cache fault as inevitable.
- [FAST 2021 locality/deduplication](https://www.usenix.org/conference/fast21/presentation/zou) rearranges stored chunks across versions to avoid fragmentation. Our test instead changes servicing order and makes no rewrite.
- [MiDedup 2026](https://ieeexplore.ieee.org/abstract/document/11458742) evaluates cross-layer layout reorganization and hybrid granularity; abstract/outlet metadata only where full text is restricted.
- [Residency-Aware Rewriting 2026](https://www.sciencedirect.com/science/article/abs/pii/S0167739X2600422X) is a current source on container-level reuse; publisher abstract available. Page reads in our single-base replay are not containers in those papers.
