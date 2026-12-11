# MA1514: native raw sampler parity with a width-gated sweep

Keep DF72's binary-search projection for fewer than 512 live rows. On wider tables, sort its 16 byte positions in fixed scratch, sweep actual pack entries, then visit the exact original record indexes in original stratum order. The same selected records are decoded, verified and passed to the same compressor; no cutoff, classification, per-pack budget, or per-pass accounting changes.

Create six real fully raw packs over short, mixed-width, and filtered-live controls. Every original/sweep pair returned the identical floating-point estimate, read count and budget error across seven limits, including partial budgets (42 pairs). At 8,192 physical / 6,144 live records the actual sampler fell **1,080,062→1,029,987 B** per estimate and removed one allocation; grouped median elapsed was 1.70→1.50 ms. At 832 / 624 live it saved about 5.4 KiB; the 94-record binary control was unchanged within noise. Layout loading and compressor memory still dominate, so don't extrapolate the isolated MA1512 1 MiB result to an entire typical sampler.

Keep the small-table fallback. A final source-stamped production patch needs its explicit stock parity and the normal/race DF72 maintenance lanes. Apply the test-only engine diff with the supplied Go tests at DF71/72.
