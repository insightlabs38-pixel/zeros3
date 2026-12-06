# MA144: bounded scratch for verified packed destination copies

**EFFECTIVE. Select the guarded patch.** The destination-copy proof hashes and discards data. Retain its stored/read buffer and, when compressed, decoded buffer per worker. Neither escapes the proof. Ordinary returning CAS reads and deferred raw source carry still use their original detached bytes. The guarded arm holds at most 128 KiB per body plus one record-header reservation; larger logical records take the incumbent path. No format or published data-layout change.

| Two-worker 64 KiB proof fixture | Allocated, MA143 | Allocated, guarded | Median wall ratio |
|---|---:|---:|---:|
| Raw | 14.16 MB | 0.16 MB | 0.327× |
| DEFLATE | 12.73 MB | 0.15 MB | 0.582× |
| Blocked DEFLATE | 13.26 MB | 0.31 MB | 0.928× |

36 samples per lane and variant across six alternating cohorts; 1,008 measurements in the final grid. These are scoped proof timings, not process RSS or full rebalance acceleration. Stored-only saves raw allocations but leaves DEFLATE decode bytes. The header-aware class prevents 64 KiB raw scratch rounding to 128 KiB just to hold a header. At 4 KiB DEFLATE, more than 97% less allocation with approximately flat two-worker wall.

Maximum-width raw/blocked records get no scratch. Separate-binary timing for the largest blocked lane still varied. The 96-record, same-binary guard-versus-predecessor dispatch produced 1.023× median paired wall with GC and 0.989× without (16 pairs each); no material allocation change. The direct guard test proves those large records do not even activate scratch on a fresh worker.

The guarded patch passed nine ordinary native tests and 12 targeted race executions. Cases included exact hot/warm parity, media damage rejection, retained returning-read bytes, live loopback offload (eight packs, 135 digests), native cold codecs, tier rewrite and crash convergence, raw carry, and bounded worker scratch. Go vet and standalone build passed; full suite not run. Use REPRODUCE.md and the exact hashes in raw/guarded-hashes.txt.

Next: deep Verify and general survivor gates also discard CAS results but use a richer selection path. Preserve pack/loose precedence, active publication waits, duplicate fallback, and trace hooks before trying the same optimization there.
