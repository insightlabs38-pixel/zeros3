# Parquet audit handoff

Base: integrated DF65/66 `097a411a83bf7e7a323ddc16d3c9f05e929b0b40`. Reuse patch files, not the whole audit branch. All results preserve existing producer bytes and persistent formats unless marked otherwise.

1. **Qualified stack:** [MA1085 patch](MA1085/typed-parquet-replay.patch) already includes [MA1081](MA1081/RESULT.md) fixed-width transfer and the earlier parse-once ranges and typed leaf expansion. Do not reapply those on top. The final wide range receipts reduced process CPU 38–45% and allocated bytes 41–43% against the same bulk-read baseline. Scoped race, strict identity and signed reads were checked. No HTTP timing claim.
2. **Independent qualified V2 patch:** [MA1089](MA1089/RESULT.md) isolates 2.7–5.4% lower total replay allocation on V2 producers with no V1 change; [MA1093](MA1093/RESULT.md) qualifies the small clean patch separately. No robust CPU improvement.
3. **Leave held:** LZ4 trace shortcuts pay off on isolated pages but not native migration ([MA1076](MA1076/RESULT.md)); generic buffer ownership, direct seeks, level materialization and stripe specialization were not broad defaults. Likewise [LR407](LR407/RESULT.md) improves isolated cutter arithmetic but fails the native [MA1090](MA1090/RESULT.md) gate.
4. **Still measuring:** warmed traced Brotli attribution and variable-width group copy. Neither is needed for this stack. Next research question: when does bounded reuse of the validated typed Parquet metadata pay under a mixed root working set?

- **Independent qualified Brotli trace allocation:** [MA1094](MA1094/RESULT.md) keeps only bounded output staging and checked raw spans; −53% direct traced allocation, not a claim about complete migration. [MA1095](MA1095/PLAN.md) qualifies the combined V2/Brotli path.
- **Metadata economics:** [LR410](LR410/RESULT.md) finds large hot-root wins but shows a destructive admission cliff when 2 MiB is too small for two large roots. No default cache.