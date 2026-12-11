# MA1246: single-PUT sealed pack allocation screen

**Outcome: useful positive-path candidate; no production change.** Compare buffered stock upload against fixed-length immutable ReaderAt payload plus the exact established whole SHA. Native sealed packs from pinned nginx data with distinct record prefixes (7, 40 and 127 physical records), authenticated localhost origin, five crossed pairs per size. Every run sent one PUT, made exactly two source passes including the shared pre-hash, and matched HEAD size and full signed SHA readback. The source's file remains open until the request body closes.

| Physical pack bytes | Allocations, median buffered → ReaderAt | Median paired upload time |
|---:|---:|---:|
| 918,060 | 3.00 → 2.06 MB | 0.756× |
| 5,245,680 | 9.79 → 3.97 MB | 0.827× |
| 16,654,860 | 23.18 → 0.65 MB | 0.747× |

The process includes the loopback receiver, and Go reuse caused large allocation variance. All allocation pairs improved, but these numbers are not client peak memory. Upload time begins after the common pre-hash, so the receiver-backed arm avoids both the part-sized source copy and stock's later payload rehash; timing cannot attribute the two independently. One 16.65 MB candidate took 4.14× longer despite a lower median, so no general speed claim. The next defensible check is to preserve the existing request runner, counters and lifecycle while separating client allocation from server reuse.
