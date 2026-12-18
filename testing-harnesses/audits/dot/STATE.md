# Audit checkpoint

- [Seventeen-part cumulative patch](consolidation-df124/df124-consolidation.patch) and [independent byte-exact replay](consolidation-df124/replay.log) from DF124 `f6020da0439d4ae0cfb017bd66b943afba88cefd`. Last native implementation `70a280b9f58080e16dc7a1f3b54f6bf7398353af`; engine `f5b5fb8f8de4a0c38e38d4c4c23eef43fb64ec64`.
- [Grouped LIST cursor reuse](consolidation-df124/grouped-seek.md) avoids repeated allocations while preserving the existing seek and verification path.
- [Namespace comparison](consolidation-df124/namespace-compare.md) uses allocation-free direct lexical relations with mixed-workload and signed replay evidence.
- [Object LIST](consolidation-df124/object-list.md) avoids redundant cursor copies and empty-page snapshots and preserves a pending read error on a grouped seek.
- [Multipart part bitmap](consolidation-df124/list-parts-bitmap.md) remains experimental: faster scans and exact signed output did not settle ext4 writer-tail behavior.
- [Multipart cursor LIST](consolidation-df124/multipart-cursor.md) filters prefix misses before cursors and bounds flat-page selection. The [selection crossover study](consolidation-df124/multipart-selection-study.md) made no additional default change.
- [Multipart zero-page LIST](consolidation-df124/multipart-zero.md) skips upload collection after the bucket check; the original marker-before-prefix optimization remains held.
- [Wide flat multipart LIST](consolidation-df124/multipart-flat-top.md) bounds first-page sorting without changing persisted state, cursor ordering, or the locked data capture. Results distinguish fixed-rate writer tail from unlimited reader pressure.
- [Cold offload hint](consolidation-df124/offload-hint-root-removal.md) refreshes scheduling after relevant root removal without waking cold reclassification on the measured hot-prune control. Full offload authorization, proofs and 24-hour hold remain unchanged. Focused ordinary/race and both Linux builds passed. The [descriptor guard](consolidation-df124/descriptor-idle-guard.md) remains covered.
- [Combined LIST qualification](consolidation-df124/list-milestone-qualification.md) on the previous engine: fast and strict retire-all passed; strict native remains partial because the runner forbids child tracing in one test.
- [IDEAS.md](IDEAS.md) holds unaccepted directions. Publish exclusively to `audit/dot`; the upstream and Duet refs remain read-only.
