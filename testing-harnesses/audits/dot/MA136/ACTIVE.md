# MA136 active: lazy small-pack writer and direct headers
Preferred MA135 SHA-256 bed3aae4d06ef828a7e61e188dd21eb0a0d3c030eb4f622ec994eb67fa402ed9 on frozen DF44 f59a37a6a703ecfe893fb522540d822336de658b.

Two independent mechanisms: leave the async hash/write/fsync pipeline unallocated until a full buffer is submitted, and write record headers directly into an unpublished buffer when they fit. Required final fsync, flushed-byte accounting, error propagation and wire bytes must not change. Large streams still enter the existing pipeline. Small writers can stay on the existing synchronous path when no buffer fills.

First four-lane local controls passed staged writes and matched five pack byte digests. A 24-writer small-payload controlled snapshot dropped from about 50.4 MB and 72 goroutines to 6.3 MB and none when deferring startup. Await paired CPU/alloc controls, direct header boundary and ordinary file error tests, focused native compaction/repack and race qualification. Do not infer RSS, service latency or storage savings from the heap snapshot.
