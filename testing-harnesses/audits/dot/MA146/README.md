# MA146: isolated remote-proof physical read windows

**EFFECTIVE for verified cold GET count. Select the isolated remote arm.** Present a bounded window only to discard-only CAS proof, after ordinary copy selection and only when the current snapshot and open pack file still agree. Keep the ordinary packed-reader function unchanged. Each record still receives its own exact header, codec-table and logical digest checks. A mismatched/stale/failed hint falls back to regular read and duplicate policy.

| Full Verify, authenticated cold loopback | MA145 GETs | Selected GETs | Bytes, both | Paired median wall |
|---|---:|---:|---:|---:|
| 64 MiB page cache | 164 | 80 | 16,200,161 | 0.844× |
| Cache disabled | 315 | 229 | 25,798,482 | 0.872× |

36 pairs per lane, across six alternating cohorts, serialized reports exact. Cohort medians ranged 0.719–1.001× cached and 0.759–1.043× uncached. This is per-fixture loopback, not promised production latency. Full local segmented and larger packed Verify measured 1.013× / 0.956× paired medians; no general local acceleration is claimed. Same-binary local checker controls varied with GC settings; returning packed-reader code is identical and no local-only store builds a hint.

The unguarded version did 43 GETs and 8.60 MB when all 135 chunks were already loose, versus zero stock. The selected arm also did zero. Alternating shadows keep 67 calls and 5,452,118 bytes on both. With no shadows, the scoped chunk pass fell 133→49 GETs at identical bytes. The cache-off full-Verify overfetch in the first prototype disappeared after requiring exact size and scratch eligibility.

The 256 KiB single-buffer cap is per deep-Verify worker, with no additional per-record sort-storage growth on amd64. Skip retired, open, size-ineligible, locally shadowed and stale-snapshot records. Fault test covers a bad hinted record without poisoning its neighbors and verifies detached caller bytes. No data/storage format changes. See QUALIFICATION.md and REPRODUCE.md.

Next: MA147 measures whether blocked-DEFLATE proof can fold one decoded block at a time instead of materializing a full upper-tail record. It must preserve per-block plus whole-record hashes and the native LZRC parallel path.
