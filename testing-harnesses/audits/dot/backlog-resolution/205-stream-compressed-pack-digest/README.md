# 205: streaming body digest in compression-capable rooted builders

**Held selective opportunity, not adopted as written.** DF130-I1 asks whether an encoded pack could avoid an extra body scan. Owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, base engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a, experiment/replay 9bfac8f5357c67b7283c542339545500c271191a. Instead of changing the pack index/format, retain ordinary verified body SHA by streaming it when rooted builder has a compressor, while still selecting the existing rooted ID for all-raw output. Finish uses the existing body digest if present, otherwise the unchanged full readback. Verification/publication/readback not changed.

Actual native pack builder and publication on real CLDR and gzip bytes and mixed control, 16MiB at 64KiB records. Candidate and stock have identical full pack SHA and pack ID across all repetitions, exact native full verification and CAS record reads. Initial 32 interleaved cases (4 families ×2 reps ×2 alternations ×2 engines), three fresh confirmation pairs, and 18 compression-enabled all-raw/random/gzip/mixed control cases with CPU measurement. Each mode has exactly one file hash across stock and candidate.

| Mode | Initial stock finish | Candidate finish | Stock overall | Candidate overall |
|---|---:|---:|---:|---:|
| text (256 coded) | 1.386 ms | 0.173 ms | 96.85 ms | 97.31 ms |
| gzip (1 coded) | 14.52 ms | 0.301 ms | 55.64 ms | 42.20 ms |
| mixed (129 coded) | 8.058 ms | 0.164 ms | 68.46 ms | 77.35 ms |
| raw text (nil compressor) | 0.254 ms | 0.199 ms | 13.57 ms | 12.82 ms |

Fresh three-pair confirmation: gzip overall63.98→45.10ms and Finish17.73→0.267ms; mixed overall86.86→85.20ms and Finish10.33→0.236ms. Both confirm streams printed 3 PASS; initial shell typo omitted the per-run exit files, so the PASS counts and full logs are retained instead. Focused control with proper exit receipts:
- gzip wall56.50→42.95ms, Finish15.795→0.282ms, CPU64.50→60.70ms.
- mixed wall78.80→75.83ms, Finish9.90→0.215ms, CPU83.43→86.25ms.
- random compressor-enabled all-raw wall24.89→27.51ms, Finish0.210→0.295ms, CPU31.76→43.76ms (+38%). All raw retains identical rooted bytes, but streaming hash is redundant.

The nonaccepted candidate removes a substantial pack-finalization stall when compression actually selects a coded record. The all-raw compressor-enabled CPU penalty invalidates unconditional streaming. Follow up with a bounded early-coded-record decision before the first writer buffer is submitted; later coded records use incumbent readback, raw builds never start hashing. No new digest representation, no weaker proof.

Producer identity and independent exact replay pass. No race qualification for this rejected variant. Reproduce with experimental.patch applied to exact source and retained initial/updated fixture; ordinary TestBacklogPack205Digest with real fixtures under ZEROS3_LZRC131_ROOT. Updated fixture adds random all-raw and CPU controls. The initial duplicate Go test definitions must be compiled separately, not together.
