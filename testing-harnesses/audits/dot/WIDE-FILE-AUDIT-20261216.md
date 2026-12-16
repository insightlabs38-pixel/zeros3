# Wide-file audit checkpoint, 2026-12-16 UTC
Read-only baseline DF117/118: ad28b485ba392d39b0d001ebfde469ff54dc1ed3. No integration or default changes.

| Finding | Evidence | Decision |
|---|---|---|
| Wide Parquet Bloom filters share a large authenticated member | [MA4470](ma4470/README.md) measures 22.0→1.54 MB and 13.0→1.34 MB across two real filter batches. | Preserve guarded standalone patch. |
| Existing decoder can read the split writer output | [MA4474](ma4474/README.md): exact 176 signed structural ranges in ordinary/race, whole and deep verified; allocated footprint +545 KB across the fixture store. | Do not ignore whole-request fanout or infer a general storage delta. |
| Avoid per-gap producer roster rescans | [MA4480](ma4480/README.md): 1,024 constructed gaps 118.44→0.76 ms dispatch; [MA4482](ma4482/README.md): real transformed three-gap table gives exact recipe parity with scan version and 7.97→1.54 MB demand instead of stock. | Prefer the indexed variant to scan-per-gap for wide files only after whole/cache controls. |
| Cached clips can trade memory against repeated verification | [LR1078](lr1078/README.md) reverses by budget and competition. | Model only; don't add byte caches without verified immutability and measured competition. |
| RocksDB footer may repeatedly read a whole 290 KB tail | [MA4478](ma4478/README.md): exact native signed controls, including partitioned-filter fallback. | No writer-only compatible split of the SST tail; member-length microfix remains separate. |
| Vortex's sparse projected columns can overmerge | [LR1080](lr1080/README.md), [LR1082](lr1082/README.md), [LR1084](lr1084/README.md): actual loopback request geometry, controlled row-count reversal, explicit request budget model. | This is client planning/layout, not evidence that ZeroS3 can silently shrink a requested range. |
| File version churn changes which encoding is best | [LR1086](lr1086/README.md): real byte-identity screen, strongly localized Vortex edits and broad append churn relative to Parquet. | Await physical CDC history, not fixed-grid assumptions. |

Unfinished gates: [MA4476](ma4476/PLAN.md) whole/warm reads, [MA4484](ma4484/PLAN.md) avoid pointless page-cache lookups, [MA4486](ma4486/PLAN.md) SST size lookup, [MA4488](ma4488/PLAN.md) signed Vortex geometry, [MA4490](ma4490/PLAN.md) actual retained occupancy. Progress should follow exact sealed receipts and not depend on this document being current.
