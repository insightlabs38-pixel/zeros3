# MA2097: perturbing compiled-program admission
Use 77 real native compiled programs from published curl, nginx and
zstd sources. Replay two fixed traces in the native cache at four
budgets. Mode 0 uses wide offsets; 1 uses narrow offsets for both
resident accounting and maximum entry eligibility; 2 still charges
actual narrow bytes but tests eligibility using the old wide weight.
Check exact decoded programs and the byte cap.

| Trace, limit | Wide | Narrow | Narrow + old gate |
|---|---:|---:|---:|
| Loop, 32 KiB | 118 | 108 | 135 |
| Loop, 64 KiB | 193 | 251 | 251 |
| Loop, 96 KiB | 340 | 343 | 436 |
| Loop, 120 KiB | 349 | 445 | 445 |
| Hot churn, 32 KiB | 399 | 424 | 399 |

At higher limits hot-churn hits stay at 449. These are native hit
counts on constructed request orders, not HTTP throughput. The single
eligibility guard trades one workload for another; retain MA2089 as a
footprint improvement, without this policy change.
