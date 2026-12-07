# MA471: warm ranges through the physical store

Actual scratch-store representations, opened through the native root reader, compared baseline and authenticated-only owned-cache patch in A/B/B/A order, three process samples each. Every timed 4 KiB result was compared with the original bytes, and the benchmark asserted whether the parsed recipe was cached. This tests a warm server/OS path with persisted components, not a server or OS restart.

| Columns | Baseline median | Guarded median | Allocated bytes/op | Allocations/op |
|---|---:|---:|---:|---:|
| 16 | 133 µs | 147 µs | 311,989 → 311,989 | 306 → 306 |
| 128 | 205 µs | 132 µs | 419,961 → 310,353 | 690 → 283 |
| 1,024 | 609 µs | 120 µs | 1,265,839 → 394,092 | 3,361 → 255 |

The 1,024-column case used 69% less allocated volume and was 5.1× as fast under this repeated-read workload. The 16-column control never cached, had identical allocation, but median time was 10.5% higher on this host; do not claim unchanged narrow latency from this run. This is a synthetic column-width sweep, not production hit-rate evidence. See [first-miss cost](STORED_AND_COLD.md) and [admission comparison](../MA476/README.md).

The guarded source SHA-256 is in raw/auth-candidate/source.sha256. All eight focused tests and their race counterparts pass, covering physical, dictionary, page, generic parallel and producer-identity paths. Vet and standalone build also pass. The tests also confirm the internal test-only no-verify path never admits a derived entry. No selection here; admission tradeoff and integration with new MA465/474 code are separate decisions.
