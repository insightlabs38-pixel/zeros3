# Audit checkpoint

- [Eleven-part cumulative patch](consolidation-df124/df124-consolidation.patch) and [independent byte-exact replay](consolidation-df124/replay.log) from DF124 `f6020da0439d4ae0cfb017bd66b943afba88cefd`. Last native implementation `13883046b0ea14d354855d89e3f15bd50f141cb2`; engine `4426592dcc74556e3b08068169550d498d054805`.
- [Cold offload hint](consolidation-df124/offload-hint-root-removal.md) refreshes scheduling after relevant root removal without waking cold reclassification on the measured hot-prune control. Full offload authorization, proofs and 24-hour hold remain unchanged. Focused ordinary/race and both Linux builds passed. The [descriptor guard](consolidation-df124/descriptor-idle-guard.md) remains covered.
- Combined qualification still refers to the earlier frozen engine: [standard fast passed](consolidation-df124/post-resume-fast.md), [strict authority remains partial](consolidation-df124/post-resume-authority.md). No combined result is claimed for the latest changes.
- [IDEAS.md](IDEAS.md) holds unaccepted directions. Publish exclusively to `audit/dot`; the upstream and Duet refs remain read-only.
