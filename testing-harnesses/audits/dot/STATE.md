# Audit checkpoint

- [Twenty-three-part cumulative patch](consolidation-df124/df124-consolidation.patch) and [independent byte-exact replay](consolidation-df124/replay.log) from DF124 `f6020da0439d4ae0cfb017bd66b943afba88cefd`. Last native implementation `ce1748ca12a94de84617e58c555e82f850506320`; engine `0caa811b6d4a4ffdc177a1699029df7c18cc6975`.
- [Scoped store statistics](consolidation-df124/scoped-stats.md) preserve full validation while avoiding unused materialization; five real CLI outputs match.
- [Ordered broad prune planning](consolidation-df124/ordered-prune.md) skips materializing protected rows after complete validation; exact-key and age-only planning stay stock.
- [Streamed history prune](consolidation-df124/stream-prune.md) preserves journal bytes and cold-root signaling while reducing allocation.
- [Sparse history-prune retirement](consolidation-df124/prune-membership.md) bounds membership work by removed digests; native journal, signed reply and reopen controls matched.
- [History listing and replication liveness](consolidation-df124/history-siblings.md) avoid copying private lists or materializing unused history during a live-reference check. Signed responses matched in normal and race lanes.
- [Persisted archived-version lookup](consolidation-df124/history-point.md) validates every row while decoding only the requested version; focused and race checks plus signed v1/v3 byte comparison passed.
- [Grouped LIST cursor reuse](consolidation-df124/grouped-seek.md) avoids repeated allocations while preserving the existing seek and verification path.
- [Namespace comparison](consolidation-df124/namespace-compare.md) uses allocation-free direct lexical relations with mixed-workload and signed replay evidence.
- [Object LIST](consolidation-df124/object-list.md) avoids redundant cursor copies and empty-page snapshots and preserves a pending read error on a grouped seek.
- [Multipart part bitmap](consolidation-df124/list-parts-bitmap.md) remains experimental: faster scans and exact signed output did not settle ext4 writer-tail behavior.
- [Multipart cursor LIST](consolidation-df124/multipart-cursor.md) filters prefix misses before cursors and bounds flat-page selection. The [selection crossover study](consolidation-df124/multipart-selection-study.md) made no additional default change.
- [Multipart zero-page LIST](consolidation-df124/multipart-zero.md) skips upload collection after the bucket check; the original marker-before-prefix optimization remains held.
- [Wide flat multipart LIST](consolidation-df124/multipart-flat-top.md) bounds first-page sorting without changing persisted state, cursor ordering, or the locked data capture. Results distinguish fixed-rate writer tail from unlimited reader pressure.
- [Cold offload hint](consolidation-df124/offload-hint-root-removal.md) refreshes scheduling after relevant root removal without waking cold reclassification on the measured hot-prune control. Full offload authorization, proofs and 24-hour hold remain unchanged. Focused ordinary/race and both Linux builds passed. The [descriptor guard](consolidation-df124/descriptor-idle-guard.md) remains covered.
- [Combined history and prune qualification](consolidation-df124/history-milestone-qualification.md) on the preceding engine: standard fast and strict retire-all passed; strict native remains partial due host child-tracing restrictions.
- [Combined LIST qualification](consolidation-df124/list-milestone-qualification.md) on the previous engine: fast and strict retire-all passed; strict native remains partial because the runner forbids child tracing in one test.
- [IDEAS.md](IDEAS.md) holds unaccepted directions. Publish exclusively to `audit/dot`; the upstream and Duet refs remain read-only.
