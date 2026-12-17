# Audit checkpoint

- [Single cumulative patch](consolidation-df124/df124-consolidation.patch) and [byte-exact replay](consolidation-df124/replay.log) from DF124 `f6020da0439d4ae0cfb017bd66b943afba88cefd`. Last implementation `43e9fdb0ee2824236e4d8905440bd1ed123add00`; engine `da1674333dec1cdcd7a0d00b682915aaaef77ab4`.
- Signed-serving and native consolidation history retained. [Multipart](consolidation-df124/checkpoint-multipart.md) and [bucket-only](consolidation-df124/checkpoint-bucket.md) journal debt fixes passed focused, race, cuts and both Linux builds. Separate native commits in one seven-part patch.
- The broad multipart LIST candidate stays out of native code. Next: guarded cursor ablation, frozen checkpoint capture cost, and late writes behind the online prune caller's synchronous checkpoint. See [IDEAS.md](IDEAS.md).
- Initial consolidation fast and strict retire-all passed. Child tracing for strict native authority remains unavailable on this host. The resumed revision has not had combined qualification; use unchanged gates at the next major stopping point.
- Work continues. Publish only to `audit/dot`; upstream and Duet refs stay read-only.
