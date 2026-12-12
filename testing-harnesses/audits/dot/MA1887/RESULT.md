# MA1887: Authority-body deep verification reuses output scratch

Actual migration and repack of edited Go 1.27 net/http data on pinned
DF79; exact reads and 24 matching isolated/complete Verify reports.
Four rotated repeats per layout. Every authority body still has a fresh
independent scan context and a complete length and SHA-256 check.

| Lane | Live bodies | Stock / reuse / two-worker wall ms | Allocated MB |
|---|---:|---:|---:|
| Small, many | 20 | 35.43 / 33.00 / 18.01 | 14.57 / 9.94 / 10.19 |
| Wide, fewer | 16 | 58.21 / 55.32 / 32.62 | 37.52 / 33.57 / 33.85 |

Reuse alone saves 32% and 11% allocation **in the authority-body phase**.
Parallelism improved isolated wall time; it is a separate decision and
can increase concurrently retained decode state. Qualify the serial
scratch change independently of a full-store parallel recommendation.
