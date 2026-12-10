# MA847: compact proven Git spans cover mixed working sets under equal caps
Eight production-proven Git roots in one real store. **3,456 exact 4 KiB reads** across uniform, 82%-hot and rotating-hot schedules. Compared incumbent whole-object FIFO and a compact proof-only span FIFO; same byte caps, same maximum one-half-cap admission rule, cold plan-table reads charged. Ratios of source-observed logical bytes (compact / incumbent):

| Budget | Uniform | 82% hot | Rotating |
|---|---:|---:|---:|
| 128 KiB | .129 | .050 | .111 |
| 512 KiB | .048 | .038 | .038 |
| 2 MiB | .090 | .486 | .344 |

- None of these whole packs fit the incumbent half-cap rule at 128 or 512 KiB. This magnifies the small-cap difference and is not evidence against alternate whole-body admission policies.
- At 2 MiB the whole cache did admit content and attained 115/177/172 hits of 192 with **2.04–2.06 MB** peak cached content. The compact plan captured all eight objects with **0.542 MB** structural peak and 184 hits, but each plan hit still reads the overlapping components. Do not equate hit types, or logical/source stored bytes to OS device I/O.
- The dedicated warmed single-object test still gives zero source reads for whole cache. These are three deterministic short local working sets, not latency data or an adoption decision. The timed next test adds a 100%-hot control.
[Exact local receipts](raw/oracle.log); requires [MA844](../MA844/ma844_test.go) and [MA846](../MA846/ma846_test.go).
