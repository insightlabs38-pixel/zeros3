# LR478: reuse the maintenance mark's verified manifest ranks

Test-only offline variant. Build the existing live-manifest table with verified current roots in key order before inserting remaining live digests. Use its ordinal positions for ranking staged hot records. This avoids any separate rank map or namespace projection pass. Compare against LR477 projected staging under the same plan and writer. All output pack IDs matched; both source fixtures had four paired rewrites, sampled exact data reads and deep checks.

| Source | Projected temporary rank entries → reused | Allocated through repack | Median elapsed and faster pairs |
|---|---:|---:|---:|
| 8,192 roots, full | 8,192→0 | 149.33→148.83 MB | 0.75→0.89 s, 1/4 |
| 16,384 roots, one source of 16 | 1,024→0 | 61.99→62.50 MB | 0.167→0.174 s, 2/4 |

Eliminating a table did not yield a reliable end-to-end gain: this version still made an additional loop over verification steps and repeatedly hashed rank digests during sort. Keep the simpler projected candidate as the measured allocation improvement. Separate key-decoration and in-mark table population are follow-ups; do not select this version as default.
