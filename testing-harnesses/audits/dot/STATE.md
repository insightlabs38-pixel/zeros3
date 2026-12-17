# Audit checkpoint

- [Single cumulative DF124 patch](consolidation-df124/df124-consolidation.patch) and [byte-exact replay](consolidation-df124/replay.log), pinned base `f6020da0439d4ae0cfb017bd66b943afba88cefd`.
- Last implementation `5a7d534f05a049c5d4627ce3853c15eb0e41ff42`; engine `8131c439afcc4b829dbe0814789a6c75506ab585`. The [online-prune checkpoint](consolidation-df124/checkpoint-online-prune.md) now rearms genuine debt after successful publication; [multipart](consolidation-df124/checkpoint-multipart.md) and [bucket](consolidation-df124/checkpoint-bucket.md) triggers remain covered.
- Capture-sort placement is under native composition checks. Broad multipart LIST remains held; read/write and guard experiments are in [IDEAS.md](IDEAS.md).
- Focused tests, crash cuts, race and both Linux builds passed for the carried patches. Combined qualification is pending the next milestone. Initial strict native authority still lacks child tracing on this host; do not hide the test or alter the standard gates.
- Publish exclusively to `audit/dot`; all upstream and Duet refs remain read-only.
