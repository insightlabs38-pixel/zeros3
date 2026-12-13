# LR768: avoid a durable ledger? Test coarse volatile fences first

[Google Cloud Storage](https://docs.cloud.google.com/storage/docs/request-preconditions)
distinguishes generation checks for an existing object from
a zero-generation check for present absence. [Amazon S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/conditional-writes.html)
likewise explicitly accepts If-None-Match with a current
delete marker. Those are current-state preconditions, not
proof of an operation's previous completion.

[Ananke, FAST 2025](https://www.usenix.org/system/files/fast25-liu-jing.pdf)
pairs request identity with protected progress information for
replaying its in-flight operations after a filesystem process
crash (§5.2). It does not solve per-object, multi-peer locking
or prove those progress records survive a host/storage loss.
The transferable idea is to separate an invalidated execution
epoch from a missing acknowledgement.

Run `node epoch-model.mjs`. The finite model compares acts
under one absent-key observation, requiring any first attempt
and replay to have the same guard. Epoch change invalidates
volatile observations. Across 299,593 occurrence prefixes,
absent-only admitted 36,192 stale writes; global, striped and
same-key fences admitted zero. Counts include repeated events
across prefixes; they are not an observed workload frequency.

Collision cost is the reason not to ship a simple stripe fence.
With 32 distinct keys described together and no background
writes, only 830 of 6,000 spread batches completed at 256
stripes, and 5,270 at 4,096 stripes. With 12 disjoint writes
between the window observation and execution, those counts
were 147 and 4,846. Counters need 2 KiB and 32 KiB respectively
at eight bytes each, before synchronization and namespace
metadata. Even siblings invalidate each other under the
per-item journal publication contract. Very coarse counters
require batching semantics to change to avoid that outcome.

Reject as a drop-in. For a future design, compare bounded
same-key pinning during an issuing process epoch (on expired
token or restart, report unresolved) and identity tied to
already-durable publication. Neither is an engine change here.
