# MA1252: distinguish client buffer allocation from the receiver

**Outcome: two distinct options; qualify the smaller one-pass buffered change first.** The authenticated loopback origin ran as a separate process of the test binary, so allocations below are client-process only (still not peak RSS). Fifteen crossed triples across three sealed pack sizes. Every arm sent exactly one PUT, and all 45 signed HEAD lengths and full readback proofs matched. Both stock and ReaderAt read each source twice, including the pre-hash; the one-pass owned buffer read it once.

| Pack bytes | Client alloc: stock / ReaderAt / one-pass buffer | Preparation+PUT median | ReaderAt / one-pass paired time |
|---:|---:|---:|---:|
| 918,060 | 1.016 MB / 89.8 KB / 0.983 MB | 5.09 / 4.07 / 4.17 ms | 0.869× / 0.842× |
| 5,245,680 | 5.374 MB / 89.7 KB / 5.342 MB | 18.49 / 13.20 / 13.76 ms | 0.739× / 0.776× |
| 16,654,860 | 16.786 MB / 89.7 KB / 16.753 MB | 59.08 / 42.63 / 45.46 ms | 0.761× / 0.764× |

The large ReaderAt arm had one 2.006× time outlier; its allocation result held in all 15 pairs. A one-pass buffer saves source work but not a part-sized allocation; it avoids adding new body ownership and replay semantics. These ordinary positive-path fixtures do not establish deployment throughput, filesystem physical-read counts, or a retry guarantee. Next qualify the one-pass buffer without changing the existing retry/counter/readback path. Keep ReaderAt as an independent later memory patch.
