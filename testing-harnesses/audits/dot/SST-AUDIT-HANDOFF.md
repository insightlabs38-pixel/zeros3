# SST range audit handoff

Pinned integration: DF65/66 `097a411a83bf7e7a323ddc16d3c9f05e929b0b40`. These improvements concern **exact reconstructed data ranges**, not unverified store access, whole replay, format conversion or local physical packing.

- [MA866](MA866/RESULT.md) first qualified one typed validation/parse on DF63; [LR415](LR415/RESULT.md) rebased and isolated typed-plan reuse on current wide packed roots.
- [MA1108](MA1108/RESULT.md) confirmed actual signed serving at the same 8 MiB budget. Typed memo cut wide mixed process CPU 27–42% and allocation about 64–65%, with 33/36 hits. All data and fetch validation remain in place. [MA1112](MA1112/PLAN.md) qualifies the clean typed-only patch.
- Dense extra prefixes are not selected: they cost 131 KB per wide recipe. [LR416](LR416/RESULT.md) captures the allocation benefit with 2–4 KiB sparse indexes; modest CPU not robust. It remains separate.
- Separate research: small typed SST retention via [LR417](LR417/PLAN.md) and actual Parquet+SST shared-cap effects via [MA1113](MA1113/PLAN.md). Neither is needed to use the typed-only candidate.
### Integration choices

- [MA1112](MA1112/RESULT.md) is the independently applicable, zero-fuzz SST typed-only patch, qualified on integrated DF65/66 with strict producer identity, exact signed reads and race checks. No sidecar.
- [MA1113](MA1113/RESULT.md) shows why the 8–12 MiB combined success does not justify enabling that composition down to 4 MiB.
- [MA1114](MA1114/RESULT.md) preserves the compact SST + sparse index experiment with all three SST entries resident at 4 MiB. Its reflection-based diagnostic accounting is not a production implementation.

- [MA1120](MA1120/RESULT.md) is the clean static-charge compact + sparse add-on to MA1112. It passed the isolated 4 MiB signed/race and producer checks. [MA1118](MA1118/RESULT.md) is the separate measured mixed cap experiment; do not apply its timing to MA1120. The clean mixed composition MA1125 and root-pressure holdout MA1128 are separate stages.
