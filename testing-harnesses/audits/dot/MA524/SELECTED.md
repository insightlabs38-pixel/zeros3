# MA524: select a bounded fixed-value capacity hint for short plain Parquet

**Selected audit overlay only.** Apply the tested [patch](ma524-plain-only-fixed-values.patch) on exact MA519 source `47bf7dae164d56ef020d18b1bc479ad840a2aa81bb67c5fde5a4cc30b5748985`. Before regenerating the guard: `71aaac667b413f1c3a57fa08713bf437b8ada6734828f2378b1f7de8d5823e7e`; after regeneration and normal guard recheck: `f9bb8cb7832438ef2e2af13db9ee6b9060198ab9104b54b7d467186e1fdd73da`.

Use a capacity hint only for validated known-width physical values, after a real first record, only on uncompressed pages participating in a partial request of ≤8 KiB. Count ≥16, bounded by existing page cap and 64 KiB. Variable-width, larger-span and compressed reads follow original growth. Preserve the existing helper signature for test and ordinary callers. This is per-request heap traffic, not RSS, file bytes, or a changed recipe.

Seven real fixtures, six processes with identical-binary aliases, 36,288 checked exact ranges. Plain 4 KiB allocated bytes per operation:
- DuckDB HAR16: **138,111→106,016 B** (−23.2%).
- DuckDB HAR128: **248,770→216,781 B** (−12.9%).
- Independent PyArrow: **180,244→159,436 B** (−11.5%).
- HAR561: **690,915→658,555 B** (−4.7%).
- Compressed and 64 KiB allocation controls remained within 0.01%.

31,104 further exact ranges across four mirrored repeats of the three noisier cohorts. No reproducible larger CPU regression across affected/unchanged lanes: alias-relative medians 0.98× for HAR561 4 KiB, 0.79× for PyArrow 4 KiB, and 1.04× for HAR16 Zstd 4 KiB. The latter includes **one 3.15× extreme** (other pairs 0.86/0.98/1.10), preserved and not interpreted as a global latency improvement. PyArrow unchanged 64 KiB median 1.06× versus alias, mixed pair results. Selection is based on robust allocation savings and unchanged scope, not CPU speed claims.

17 exact producer witnesses (same aggregate SHA-256), ordinary parallel, focused capacity tests, targeted race (21.541s), vet and one-file build passed. Binary SHA-256 `212e999bc115234963fd4d4bfd7d80556e893f24b2b18e5d0c3962b4167957f8`. Scope-only MA518/MA529 and independent MA532/MA537/MA534 were not stacked. Raw files: `base64 -d FILE | gzip -d`.
