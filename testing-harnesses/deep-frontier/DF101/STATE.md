# DF101 state

- Owner token: released (was df101-38c8a89682e7; DF101 pair-4 integrator and sole publisher).
- Baseline (shared with DF102): research/next 5e63f63e392cd29ea519ed6fa4024cfd0423af98 (DF99_COMPLETE DF100_COMPLETE DF99_DF100_INTEGRATED).
- Lease: RELEASED at publication (pair coordination lease, was expiring 2026-12-15T03:00:00Z).
- Status: DF101_COMPLETE DF102_COMPLETE DF101_DF102_INTEGRATED. DF101_READY 81aa030e; DF102_READY 4cb8a997 (candidate 583085f6), reviewed. Integrated and tested tree 3d2b48fc on research/df101-102-integration (source map re-derived, rgProducerSource regenerated, producer sums equal DF102's; TestDF101DF102Combined added). Later commits are STATE/README/IDEAS/receipts only.
- Qualification on 3d2b48fc, each lane once (raw/integration-*): validate.sh fast 2044/292/2; combined affected regression native 347/46/0; validate.sh authority strict retire-all 2257/282/1, native 109/11/0, no unexpected skips. Failures TestDF92LooseInventoryConcurrentPublish and TestDF100PagedPublishWriters isolated as pre-existing (baseline 102/480 and 11/240 vs integrated 94/480 and 5/240); no lane rerun.
- Remaining: none. Published by non-forced fast-forward of research/next from 5e63f63e.
