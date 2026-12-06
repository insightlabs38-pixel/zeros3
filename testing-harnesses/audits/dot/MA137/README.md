# MA137 complete: let active pack writers borrow buffers as needed
Select elastic-eight. Reuse a completed buffer when one is available, borrow another only when needed, and block at the original eight-buffer ceiling. Both file I/O and hash consumers must release each span before reuse. The producer alone tracks borrowed count; required early/final synchronization, body hash and written bytes are unchanged.

| Controlled retained Go heap, 12 open writers | Eager ring | Elastic ring |
|---|---:|---:|
| Just over 256 KiB each | 25.21 MB | 9.48 MB |
| 1 MiB each | 25.21 MB | 15.23 MB |
| 3 MiB each | 25.19 MB | 25.19 MB |

These are retained heap snapshots, not RSS. In six native concurrent mixed-size pairs, each handling 36.19 MB across 12 writers with exact digests, the active writers retained 52 buffers rather than 68 (about 13.67 versus 17.87 MB of heap). Wall-clock results varied enough to make an application speedup claim inappropriate. A separate eight-pair confirmation measured 1.03× on medium streams and 0.91× paired time on wide streams; the initial medium screen was 1.12× and the wide unpaired medians were nearly equal. Select for the memory behavior and unchanged ceiling, not a generalized throughput win. The fixed-four alternatives are retained as controls.

Tests preserved five pack byte identities and four authentic pack IDs (640 exact records); selected focused root compaction, direct pack, and repack crash-stage tests passed. Eight race repetitions verified a genuinely stalled pipe followed by byte-exact drain, partial-flush early sync, and ordinary closed-file error propagation. Standalone build and vet passed. No full root suite or external disk was exercised.
