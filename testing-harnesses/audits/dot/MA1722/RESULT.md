# MA1722 | Fuse tier placement and offload previews, not apply

Full independent patch against DF77/78 6f3505b4ce112793e6ea6245bd2485b0f8933416. It includes MA1710's binary offload accounting. If MA1710 is already applied byte-for-byte, apply only the incremental patch with patch --fuzz=0 -p1. Both paths reproduce the same verified engine.

On a configured tier rebalance preview, seal and invoke tier policy and cold-owner observers together. The offload planner reuses the result only inside the same exclusive observation and with the same pack state; otherwise it runs its ordinary scan. Do not reuse the preview for apply, online maintenance, or across a mutation. No placement, retention, signing, or persisted-format changes.

[LR563](../LR563/) found 45–47% less allocation and exact 28 report pairs in-process. This qualification compares the actual tier entry point to separately executed stock report logic, with both payload-only cold candidates and manifest-bearing ineligible packs; six exact signed reads, no remote requests on preview. Five targeted tests, four race checks including existing offload/read/recall/collect and GC-retirement lifecycle, Linux amd64 and arm64, unchanged producer checksum table. Not an end-to-end latency or SSD-device claim.
