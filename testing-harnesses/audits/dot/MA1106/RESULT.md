# MA1106: one exact compact Parquet replay portfolio

[Standalone cumulative patch](compact-parquet-portfolio.patch) applies to pristine integrated DF65/66 at zero fuzz and reproduces the tested SHA. Not an add-on to MA1085, MA1095, or MA1103. Includes their verified typed-range/leaf expansion, fixed-width transfer, single-allocation V2 page assembly, bounded Brotli trace output, and direct compact serving cache. Uses the existing shared read cache. Does not include optional delayed admission, experimental 88-byte projection, or coalescing.

Five normal and five race contracts passed. They cover explicit producer layouts, stock parallel replay, strict producer identity, and signed native packing/reopen. The cross-codec fixture admitted all 48 Brotli/V2 pages and reproduced each exactly; the three-root compact test retained 1,533,984 B of typed metadata / 2,860,048 B of total cache charge at the unchanged 4 MiB cap.

This is the reusable qualified patch, not production integration. Individual benchmark results in MA1085, MA1089, MA1091 and MA1098/1099 stay separate. Do not add their percentages or claim a combined timing result.
