# Audit checkpoint

- [Twenty-five-part cumulative patch](consolidation-df124/df124-consolidation.patch) and [independent byte-exact replay](consolidation-df124/replay.log) from DF124 `f6020da0439d4ae0cfb017bd66b943afba88cefd`. Last native implementation `135f7d5badc4716c0eef44503bffc1eabd0dd03f`; engine `837d4b0d836532d9704e8231114eb2ba054f081f`.
- [Resumed backup restores](consolidation-df124/backup-restore.md) reuse SHA-256 state without changing which files are verified or written.
- [Backup inventory verification](consolidation-df124/backup-inventory.md) keeps exact grammar and digests with bounded per-row scratch. Eight normal and eight race checks, real managed/sealed backup, and both Linux builds passed.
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
- [Exact optimizer shortlist study](consolidation-df124/region-shortlist.md) held both variants: synthetic gains did not reproduce materially on real source files.
- [Combined 25-part qualification](consolidation-df124/combined-25-qualification.md): fast passed, but strict retire-all retained three first-attempt failures and native authority is still blocked by runner child-tracing restrictions.

## IDEAS backlog campaign (active, 2026-12-22)

- Source pin: published DF125 `acf2bf82de896654b4f975ba9620f85de9106e7e`; engine blob `ced17be5eee2e8db7f1da671a506590c6a7598ba`. Previous 25-part portfolio consumed by DF125, not new work. Both DF125 final gates recorded failures followed by focused fixes, not a clean final gate.
- Scope: reconcile all Dot, DF and completed Duet ideas; separate replayable source/test patches before final cumulative handoff. Only `audit/dot` writable; no full validation gates. Exact assignment is the owner's Library file ZeroS3_Dot_IDEAS_Backlog_Resolution_and_Cumulative_Integration.md.
- Initial discovery: 78 Dot idea paths (including shards), 93 published DF/qualification idea paths and 20 extant F26–F45 audit refs; discover older evidence through actual repository tree. No claim that these are all unique ideas or already read. First family: shard readiness (I-001) on DF125, current `casEnsureShardDirs` still allocates both key sets even if warm. A/B compile and untouched lifecycle coverage pending; test locally with Go 1.27.0, no full gate. Next independently inspect bucket listing capture/sort (MA11) and physical pack-journal allocation work; group overlaps across logs before porting. Preserve exact evidence and avoid repeating valid previous negatives.
- Status PARTIAL/ACTIVE. No accepted new source patch yet. Next obligation: finish baseline/candidate build and focused same-host checks, read extracted idea shards and F-series completion reports, reconcile adoption and preserve discrete independent patches. No cumulative patch until substantive backlog closure.
