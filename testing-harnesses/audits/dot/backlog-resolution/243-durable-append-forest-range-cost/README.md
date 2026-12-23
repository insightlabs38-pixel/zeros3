# Durable append forest: cold and warm range-metadata economics

**Held strong architecture successor240**, exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. No new native format or production read path.

Use the actual native manifest and path-copy forest staged for every commit in four real source-series at8/128MiB, same per-append native component sink and trusted external side receipt. Close and reopen the two native stage stores. Compare existing optimized parseServedManifest plus compact servedManifest.locate on full canonical manifest bytes against a direct leaf/branch range lookup with exact root/node digest, link geometry, and validated complete leaf aggregate. This avoids creating intermediate hex strings and validates every leaf length before returning selected digest, chunk size and inner byte offset. Every result, including repeated warm queries, compares with independently parsed native servedManifest rows. Native source whole/deep verify passes. Timed stage is metadata routing only, not decoding/returning object data.

Four rotated repeats per lane. Cold uses128 varied actual historical roots and random positions, no retained decoded metadata. Warm uses final root, same128 random positions, with prior full servedManifest cached versus a bounded 256KiB raw node cache populated by those queries. All node digest checks preserved. The CAS reads are logical bytes from the native medium, not physical OS cold-cache or device IO.

| Family / size | Cold CAS bytes full/forest | Cold median ms full/forest | Warm median ms full/forest |
|---|---:|---:|---:|
| CLDR 8MiB | 233640 / 159409 | 0.836 / 1.530 | 0.006 / 0.091 |
| CLDR 128MiB | 4678616 / 227704 | 7.038 / 2.596 | 0.013 / 0.240 |
| ELF 8MiB | 504612 / 176158 | 1.091 / 1.336 | 0.010 / 0.123 |
| ELF 128MiB | 7583276 / 238880 | 10.624 / 3.407 | 0.015 / 0.228 |

Large cold metadata request bytes fall 95.1–96.9%, wall falls 63–68%, allocated bytes10.62→0.70MB and17.57→0.72MB for 128 lookups. Calls rise from128 to777/945; this matters for remote metadata. Small cold paths slower. Warm native flat lookup is far faster; absolute added cost at128MiB near2µs/query, raw warm forest backing34.6/52.2KB vs native cache charge41.7/66.5KB (not directly equal heap accounting: forest decoded root/map overhead excluded). No universal win. A qualified native design could use direct root-path reads for cold deep histories and promote a full compact served index on repeated demand, or cache typed validated nodes; do not replace warm native arrays wholesale.

This depends on a trusted root identity; the reference receipt holds both native canonical SHA and independently hashed physical forest root. Existing native journal holds one manifest SHA, so native integration must explicitly bind the new root to journal identity and graph lifetime. This is not a safe direct range shortcut with an uncommitted sidecar. Require exact native publication, recovery, old-reader feature behavior and reference counting/GC before adoption. Actual canonical durable stage evidence in240. No production changes.

Reproduce exact DF143 with included test sources and fixture.sha256, Go1.27 GOMAXPROCS=2, ZEROS3_BACKLOG_243_ROOT pointing to fixture root. Run TestBacklogManifest243Range.
