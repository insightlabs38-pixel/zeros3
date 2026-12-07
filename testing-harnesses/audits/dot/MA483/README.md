# MA483: lower allocation count alone did not qualify the slab

**Completed; retain MA480 as a candidate, not the default.** 14 bounded samples per width per source (two process invocations, A/B/B/A), each with 24 byte-identical physical-store 4 KiB reads and zero garbage collections inside the measured interval. 2,016 timed exact reads. Cold here means uncached recipe parsing, not physical cold OS cache.

| Columns | Baseline → slab process CPU | Baseline → slab allocations/op |
|---|---:|---:|
| 16 | 61.7 → 69.6 µs (+12.8%) | 306 → 306 |
| 128 | 97.5 → 94.5 µs (−3.1%) | 675 → 551 |
| 1,024 | 383.9 → 407.3 µs (+6.1%) | 3,335 → 2,343 |

The fixed process-CPU test narrows the elapsed-time disagreement but does not clear it. Allocation call count falls nearly 30% at 1,024 columns, yet allocated bytes fall less than 1% on the physical benchmark. The narrow control shifts without allocation changes. No speed or broad GC-behavior claim. Keep the exact tested patch and receipts for later; follow the profile into larger layout and node duplication instead of shipping the slab as a default.
