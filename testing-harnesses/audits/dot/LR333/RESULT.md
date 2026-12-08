# LR333: smaller ext4 eviction units did not earn their overhead
**HOLD both layouts.** Physically budgeted whole objects (MA664 reference and independent A/A) were compared to 64 KiB and 256 KiB groups. Across 41,472 signed 4 KiB responses on six actual archive bodies, all payloads matched, every settled charge equaled actual file blocks, and all stayed within the assigned cap. Client patterns are controlled and backend is in-process; no WAN timing, device-wear, directory-block, or filesystem-portability claim.

At 512 KiB on mixed scan/reuse, 64 KiB groups cut wire bytes by 1.18–1.62% across comparison brackets, but used eight surviving files and 222 evictions versus two files and 75–76 evictions. At 4 MiB on scatter, 256 KiB groups cut bytes 0.18–3.08% (9,267,801–9,316,953 vs. 9,333,337–9,562,713) and raised resident file count from 4–5 to 28 and evictions from 7–9 to 63–64. The ranges are cross-extrema, not estimates of statistical significance; narrower protocols may already saturate the target.

At 8 MiB/clustered reuse there was no wire gain: 256 KiB groups left 24 files versus six and 64 KiB left 64. At 8 MiB/scatter, 64 KiB retained 137 files instead of five for exactly the same 8,350,297 bytes and 272 GETs. Both smaller units regressed 8 MiB mixed scans by ~1.4–1.6% bytes. The group sizes change extent density and recovered occupancy as well as recency; this result does not establish an independent eviction policy speedup.

Retain the generator, tests, full-text paper checksums and raw evidence. Do not advance these layouts to holdout or new disk format absent cheaper eviction granularity; the next independent candidates are correctness fixes for existing storage and a ranked plan-cache scan reduction.

Unit correction: LR333 passed group counts 4 and 16 against DF55’s 16 KiB native pages. The results and raw logs are unchanged.
