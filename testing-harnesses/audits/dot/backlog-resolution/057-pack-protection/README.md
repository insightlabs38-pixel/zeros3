# 057: Per-pack protection sets, F47 independent port

Source [Duet F47](https://github.com/insightlabs38-pixel/zeros3/blob/8522ac9ae1164c5e1ef2b4d37b6531b6146dae97/testing-harnesses/audits/F47/README.md), pinned DF127. This individual patch ports its tested systematic per-pack Reed–Solomon protection sets to pristine DF135 (owner 6a8f18084021014b79f5b379c56c77554baa746e, source 09f279f0e8ef237400e423185b922abaf96ff9e2), not the old top-level audit engine. Four native hunks applied exactly; regenerated the current source map, CLI text and producer identity instead of copying older generated metadata. Imported existing Duet focused tests.

Scope: configured protection for sealed local packs, ordinary local repair and logical directory placement/reseating, independent checked data recovery, and existing protection retention through maintenance. No format change to ordinary packs or implicit protection overhead for stores that have not configured it. ZSPAR1, peer repair and backup remain available. Do not adopt closure-grouped placement, claim physical-domain availability, protect remote stubs/loose files or metadata through these sets, or replace resilient backup. Same-device directories are only a logical model.

## Geometry study and new default

The F47 report suggested size-aware k. Test actual verified raw packs, exact native encoder and catalog, local two parity columns, 64KiB slice, three rotated k orders, both tmpfs and ext4. Physical allocation includes files and directories.

| Approximate pack size | Ext4 allocated set k=2 | k=4 | k=8 | k=2/4/8 median encoding ms |
|---|---:|---:|---:|---|
| 64 KiB | 90,112 | 57,344 | 40,960 | 5.45 / 5.17 / 4.56 |
| 256 KiB | 286,720 | 155,648 | 90,112 | 6.32 / 6.10 / 5.30 |
| 1 MiB | 1,073,152 | 548,864 | 286,720 | 10.99 / 9.65 / 8.47 |
| 8 MiB | 8,433,664 | 4,222,976 | 2,125,824 | 57.65 / 40.05 / 32.94 |

All encoded catalogs complete. The entire raw receipt includes tmpfs controls (where tiny stage timing is noisier). Merely choosing lower k for a small pack would significantly increase parity storage here, without a local measured CPU advantage. Do not impose that heuristic as a universal default.

Instead choose the economical local default k=8 (subject to valid geometry). In a multi-domain configuration, when k is omitted, select the largest default k that tolerates a full declared domain if feasible. With m=2 and 2/3/4/5 domains this is k=2/4/6/8. Explicit k is preserved. The resolved k is stored in the existing configuration grammar. Status now explains that physical independence is not established by directory names. New ordinary native test checks the default selector and actual exact protected store using four logical same-device domains; no physical-device guarantee. This is a declared placement tradeoff, not an assertion of availability.

## Qualification

- Initial exact current owner port: seven existing F47 focused ordinary and seven outer-retire cases passed. Five nearby native pack-retirement/repair/layout/read checks passed in each mode; the originally selected optional DF78 multipart physical-cost test skipped because its environment flag was unset. That unrelated exploratory lane is not counted as qualified. The actual legacy XOR pack parity test passed separately in both modes.
- Final code (with chosen defaults and caveat), rebuilt producer identity passes. Nine ordinary and nine outer-retire cases pass, no skips, covering original F47 cases, new logical domain-default test and legacy physical pack parity. No original assertion changed. Tests operate on owned scratch stores, not external devices or a multi-host environment.
- Exact independent apply/check and byte comparison succeeded for zeros3.go and zeros3_f47_test.go. Engine blob b58a5dd142319faf7451d2858b68691f29538c77; test blob dfe00efca65c855f86a9bd94149a49a15cbdc69d; patch SHA256 77c334686eca635cc09778e9f8f7fa5cc4bf4ad528b9eba5bb648d6400390163. Go 1.27.0 linux/amd64.

Accept explicit protection mechanism with logical-domain-aware default. Real independent disk domains, large foreground interference, recoded remote closure and tighter online sync accounting are not qualified. Optional configured sync has the prior coarse per-pass pack-byte allowance, not a hard bound on every internal read/write. Future work: integrate the accounting with existing maintenance work budgets and test physical fault domains when available. This is an individual native patch only; no cumulative work.
