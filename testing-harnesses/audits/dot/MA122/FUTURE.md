# Follow-up

- Preserve the separation between accepted native record storage and independent DEFLATE scratch. Pack compressor state survives tier-mode changes; never use one scratch owner for both output candidates.
- Actual pack sizes stop at 256 KiB per record. The 1 MiB/4 MiB allocation rows are isolated capacity stress, not real format inputs or native pack benchmarks.
- Retain early budget, lazy reserve, two-block forecast and deferred digest candidates as separate ablations. Early data is not representative of a record with a compressed head and noisy tail, and accepting more growth can erase the impressive all-repetitive reduction.
- Next LR74 should examine whether an inexpensive screen distinguishes arithmetic coding profile vs true incompressibility. First-order byte histograms alone cannot rule out exact long repeats. Charge real native vs independent fallback, read work, and archived bytes.
