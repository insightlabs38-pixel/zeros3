# MA97 EFFECTIVE: bounded Snappy parse and explicit replay

Audited closed DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427, 130561–130909 and the Parquet/SST fallback call sites. DF42 was active but not closed; comparisons stayed on DF41. Patch-only publication on audit/dot.

The parser now uses a bounded bulk copy for known spans and doubles the seed when a copy overlaps. Parquet first decodes without allocating command structs when it can predict original bytes. A missed prediction collects exact recipe bytes in a second length-checked scan without allocating or copying another decoded body; forced fallback emits those bytes in the first pass. SST and existing callers can still request the same command structs. Validated explicit replay commands determine a bounded exact output reserve, and long canonical command lists use a small observed-prefix estimate bounded by remaining input, decoded length and command limit. The existing replay size check precedes its header write.

Real fallback evidence: [S2 native Go fixtures](https://github.com/klauspost/compress/tree/v1.19.0/s2) produced nine valid different Snappy blocks; stock ZeroS3 chose explicit commands for all nine (509,071 commands, 4–446,802 recipe bytes per block). System libsnappy decoded every fixture exactly. This is evidence of fallback on these producer modes, not its production prevalence. The 104 native Arrow pages, the three libsnappy bodies, and 455 Pebble Snappy data blocks remain separate comparison lanes.

Three interleaved pinned-CPU observations per arm. Listed allocated bytes are cumulative B/op, not peak RSS.

| Matched path | Base → selected | Allocated bytes per op |
|---|---:|---:|
| libsnappy fare, automatic | 10.51 → 6.46 ms | 16.99 → 5.47 MB |
| libsnappy fare, explicit replay | 6.87 → 7.64 ms | 12.34 → 6.80 MB |
| pressure, explicit replay | 165 → 74.6 µs | 1.31 → 0.527 MB |
| actual S2 Better fare, automatic (miss) | 24.73 → 24.47 ms | 25.65 → 17.79 MB |
| actual S2 Better fare, forced explicit analyze | 3.83 → 2.99 ms | 10.89 → 3.03 MB |

MA96 stack cuts the automatic S2 fare miss from 11.14 to 3.28 MB/op compared with MA96 alone; 5.10 versus 5.20 ms, not an incremental timing win. Actual S2 mixed/pressure automatic times rose by 5%/8% on the standalone MA97 build. The fixed 12-byte crossover and wordwise same-span verifier were useful on synthetic overlapping copies but not consistently better across producers. The full replay stream alternative costs 10.02 ms on the command-dense fare explicit case and allocates 434 KB/op instead of 12.34 MB; leave it experimental.

Actual S2 Best fare explicit replay allocated 8.09→2.14 MB/op, with time 5.73→6.33 ms. S2 Best mixed and pressure replay were 1.06→1.02 ms and 182→80 µs. The two native Parquet ingests allocated 158→76 and 175→81 MB/op (91.1→82.1 and 93.9→77.1 ms); the stack reduced those to 48 and 46 MB/op. Whole/range measurements were mixed.

The independent old-code reference checks exact decoded bytes, command kinds/forms, recipe bytes, and first writer/error order across 2,208 legal format and overlap cases. Native recipes and member traces, 105 direct ranges and 24 signed reads on reopened stores stayed exact. Standalone, MA96-stack, separate two-pass alternative, and third-party fixture checks have independent receipts. Focused race, vet, standalone build and differential fuzz are in raw/; no full repository suite, device or network throughput claim.

The experimental two-pass streaming fallback reduces command-array allocation more strongly on dense inputs at the cost of validating/walking twice. It is not part of the qualified patch; keep it for memory-pressure testing. Likewise do not treat any of the micro-optimizations as a storage saving. The side recipe and full original bytes are identical; LR57 will measure compressed metadata and restart overhead under actual misses.
