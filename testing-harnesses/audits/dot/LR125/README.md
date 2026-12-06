# LR125: Pack metadata work at open
**Verdict:** keep the lab. Qualify reduced scratch in MA188; do not replace the two-pass loader now.
The full-inventory fallback opens each pack twice. The first visit sizes one shared
locator slice; the second validates the header, footer, CRC, record geometry, and
duplicate rows. Persisted generation/run paths have different startup costs.

## What transferred from the literature
- [CoFS, FAST ’26](https://www.usenix.org/system/files/fast26-wang-li.pdf) uses
  dense immutable metadata to avoid repeated lookups, then verifies the filename.
  ZeroS3 already stores contiguous in-pack indexes. The corresponding problem here
  was repeated *per-file* work, not building a new hash index.
- [GogetaFS, FAST ’25](https://www.usenix.org/system/files/fast25-pan.pdf) removes
  separately durable metadata and rebuilds a lookup table from existing authority.
  That argues against independently publishing a second authoritative pack list.
- [RocksDB fast SST open](https://github.com/facebook/rocksdb/blob/main/db/external_sst_file_ingestion_job.cc)
  retrieves bounded, optional filesystem hints after publication. A hint could
  remove work here, but not at the price of skipping recovery-time checks.

## Native inventory evidence
Medians; ms and allocated MiB; original eight-row ext4 P4 comparison (nine warm,
five best-effort cold samples). All modes checked pack descriptors, bad/clash
ordering and every fixture digest's primary and duplicate locations.

| 4,096 packs, 8 rows | Warm ms | Cold ms | Alloc MiB |
|---|---:|---:|---:|
| Baseline, full validation | 20.64 | 166.54 | 7.06 |
| One-open, worker slabs | 13.60 | 160.88 | 7.53 |
| Bounded 128 retained FDs | 24.11 | 177.33 | 7.50 |
| Fixed 8 KiB worker scratch | 18.79 | 172.03 | 6.09 |
| 8 KiB + tiny pack read coalescing | 17.85 | 169.21 | 6.29 |

- One-open slabs cut 8,192→4,096 opens and 16,384→12,288 positioned reads,
  with four peak handles. Warm tmpfs P2 was 36.40→20.07 ms. But 128×1,024 rows
  raised P4 allocations 8.15→15.33 MiB, and the earlier cold P2 panel
  was 412→442 ms. Slabs retain a second row census before locator build.
- Reading each tiny local pack in one pread halves read calls but raises requested
  bytes from 2.06→6.65 MB. Cold physical reads stayed 16 MiB per pass. With
  seeded 8 KiB libarchive windows in 1,024 packs the tiny-file path does not
  fire: warm 9.38→6.69 ms for slabs, cold 214→168 ms, same 20 MiB physical bytes.
- Batched parsing/CRC improves the P2 128×1,024-row median 15.46→14.54 ms at
  original buffer size; the P4 gain was also modest (18.23→16.58 ms).
  Unconditional 8 KiB increases positioned reads 512→1,280 in this control.
  Neither parser nor extra scratch copy is selected here.

Timing excludes fixture creation, directory enumeration, cache advice, and
verification. Cache advice is per-file, not machine-wide eviction or a power-loss
test. Files were generated via the native pack builder. The corpus fixture is
a controlled layout, not an observed user store. See [reproduction](REPRODUCE.md).
