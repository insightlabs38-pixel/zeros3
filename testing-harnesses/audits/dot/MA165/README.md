# MA165: Reuse verified packed-record buffers in multipart fallback

**Selected as a reusable patch, not landed in the engine.** The serial
multipart reader copies every current chunk into its caller's slice
before asking CAS for another. Give just that reader private, bounded
stored and decoded buffers plus one reusable pack descriptor. Keep each
buffer at most 256 KiB plus any stored-record header. Oversized records
and loose reads retain their prior allocation path.

Separate the original ordinary validation policy from handle ownership:
having a descriptor no longer opts this specific reader into maintenance's
additional blocked-table policy. Ordinary digest/header/size checks,
lookup retries and fallback order remain the same. Other handle callers
and maintenance proof retain their established policy. No format change,
new cache, global pool, or retention of borrowed bytes by the caller.

| Native completion | Baseline → selected allocation | Paired time ratio |
|---|---:|---:|
| Packed random | 17,566,052 → 939,480 B | 0.777× |
| Packed periodic | 17,341,248 → 925,348 B | 0.922× |
| Packed repeated input | 17,840,368 → 907,688 B | 0.874× |
| Published DEFLATE, independent repeat | 11,020,096 → 664,536 B | 0.938× |
| Published blocked, independent repeat | 11,689,228 → 913,516 B | 0.923× |
| Six simultaneous completions, 48 MiB GOMEMLIMIT | 69,501,224 → 4,380,824 B | 0.811× |

The first DEFLATE timing panel was 1.136×; a separate 24 MiB soft heap
test was 0.844×. Allocation reduction was consistent; don't infer universal
latency gains. A 128 KiB cap left most periodic/encoded allocations in
place, while 64 KiB did worse even on random records. The truly loose control
used no pack opens and no material allocation savings. Final ETag,
whole-object SHA, exact canonical chunk refs and held readback matched.
