# Audit checkpoint

- [Thirteen-part cumulative patch](consolidation-df124/df124-consolidation.patch) and [independent byte-exact replay](consolidation-df124/replay.log) from DF124 `f6020da0439d4ae0cfb017bd66b943afba88cefd`. Last native implementation `269f06a1ccd6c209a592286340556d37e1a5d6cf`; engine `83747e72736fb758410fb50e412aba6478dec22b`.
- [Multipart zero-page LIST](consolidation-df124/multipart-zero.md) skips upload collection after the bucket check. The separate marker-before-prefix optimization is held.
- [Wide flat multipart LIST](consolidation-df124/multipart-flat-top.md) bounds first-page sorting without changing persisted state, cursor ordering, or the locked data capture. Results distinguish fixed-rate writer tail from unlimited reader pressure.
- [Cold offload hint](consolidation-df124/offload-hint-root-removal.md) refreshes scheduling after relevant root removal without waking cold reclassification on the measured hot-prune control. Full offload authorization, proofs and 24-hour hold remain unchanged. Focused ordinary/race and both Linux builds passed. The [descriptor guard](consolidation-df124/descriptor-idle-guard.md) remains covered.
- Combined qualification still refers to the earlier frozen engine: [standard fast passed](consolidation-df124/post-resume-fast.md), [strict authority remains partial](consolidation-df124/post-resume-authority.md). No combined result is claimed for the latest changes.
- [IDEAS.md](IDEAS.md) holds unaccepted directions. Publish exclusively to `audit/dot`; the upstream and Duet refs remain read-only.
