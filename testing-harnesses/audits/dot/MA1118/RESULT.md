# MA1118: accurate wrapper charges recover the mixed 4 MiB window

**The complete geometry change beat the smaller partial changes; keep it as a qualified experiment.** Same authenticated physical 4 KiB ranges over two wide Parquet, actual V2+Brotli Parquet, two wide SST, and RocksDB LZ4HC. Normal and race each checked 3,024 exact signed responses under 3/4/8 MiB, with independently scannable charge totals. The no-typed-memo control retains the ordinary wrapper cache. The Parquet arm includes accurate large Parquet wrapper charging; the SST compact arm does not change SST wrapper charging unless explicitly enabled. No live-heap or production throughput claim.

At **4 MiB** (relative to the per-round median of the two controls):

| Candidate | CPU ratio across rounds | Allocation ratio across rounds | Recipe residency (Parquet/SST) |
|---|---:|---:|---:|
| Both typed formats, accurate Parquet wrappers only | 1.24–1.83× | 1.09–1.19× | 2 / 3 |
| Both formats, accurate large wrappers for both | **0.57–0.59×** | **0.39–0.42×** | **3 / 3** |

Complete stack charged 3,871,848 bytes (977,208 Parquet typed, 1,635,808 SST typed, 1,258,832 wrappers, zero root entries in this trace). Earlier partial stack charged 4,038,407 bytes but evicted a wide Parquet recipe. Correcting only SST wrapper costs with neither typed cache did not help at 4 MiB. The improvement came from admitting the useful working set together, not from a bigger budget or a new eviction policy.

At 3 MiB the wide SST projected entries still exceeded the per-entry cap; only narrow SST and the three Parquet plans remained in mode 7. At 8 MiB both complete and partial layouts held all six typed plans and allocation was about 0.40–0.42× pooled control; one CPU control was an outlier, so don't compare their 8 MiB CPU. Counts and measurements are in the raw receipts. The clean composition is separate MA1125; MA1126 tests a narrower SST row against 3 MiB, not a claim that all six objects will fit there.
