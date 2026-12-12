# MA1961: Keep verifier scratch proportional to the valid chunk plan

Actual store-produced bundles, with exact verified stats and
complete observed chunk output. Compare deferring per-chunk
diagnostics, using plan-bounded lazy payload/decoded scratch,
and reducing the Reader buffer. Five rotated repetitions.

| Fixture | Stock / scratch+diagnostics allocated MB | Stock / 64 KiB reader calls |
|---|---:|---:|
| 864 tiny raw chunks | 2.99 / 2.34 | 2 / 11 |
| 177 wide raw chunks | 1.82 / 1.34 | 9 / 124 |
| 157 compressed chunks | 1.81 / 1.43 | 2 / 10 |

Reader returned bytes stay exact. The 64 KiB reader reduces
allocation further but increases calls materially and slows the
wide lane. Retain the original 1 MiB reader in the clean patch.
The compressed fixture was all-compressed, not mixed; qualify
a true mixed pipeline separately. No wire or integrity changes.
