# 375: Native typed mapped volume read/representation economics
Held independent DF148/F46 current-engine reference on owner DF151 41fabe8c60e7769a411d3dde0321347790e42840. Exact authentic two 96 MiB ext4 images and file objects from 370. Actual native typed volume sharing file object extents, actual offline native repack with ordinary whole compression vs existing independently verified 16 KiB and 4 KiB blocked records. All six actual reopened root images have exact whole/native deep proof, 1024 aligned image-uniform reads, 1024 file-extent-byte-weighted reads, same 1024 warm repeat, and another exact full native read. Native tracing distinguishes single-record logical/stored bytes from planned coalesced runs and actual run transfer bytes; do not conflate counters.

| Image | Repack block | Actual combined physical bytes | Cold file-weighted 1024 wall / p95 | Full native read wall |
|---|---|---:|---:|---:|
| A | whole |19.09MB|183.1ms / 588µs|279ms|
| A |16 KiB|23.64MB|128.4ms / 545µs|915ms|
| A |4 KiB|25.41MB|97.8ms / 549µs|322ms|
| B | whole |19.74MB|199.9ms / 614µs|625ms|
| B |16 KiB|24.28MB|118.7ms / 528µs|307ms|
| B |4 KiB|26.11MB|148.3ms / 720µs|354ms|

Whole compression is structurally different from native restartable encoding (including existing codec selection), so these are practical on-disk policies, not an isolated block-digest overhead measurement. Existing partial proof already functions on actual mapped typed volume reads: blocked direct record calls in file-weighted lane419–431/420–421, absent in whole arm. Native compressed whole pack costs substantially less physical storage; blanket blocked premiums are 23%/32–33%, with mixed p95/full and warm effects. No new per-block digest format is required merely to obtain authenticated partial reads. Prefer prior cost-ranked admission concept (098), with actual typed root exposure/heat and observed native read metrics; no unconditional default. Single local run per policy, complete raw traces preserved.
