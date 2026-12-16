# LR994: split SQLite WAL headers only after controlling extent geometry

Each corpus has four native SQLite WAL epochs with fresh salts and
a matching checkpointed base. Keep every WAL header, frame header
and payload byte; reassemble exact archived bytes and verify all
16 paired bases reopen with the same query digest and integrity check.
Test 4/16 KiB page sizes, deliberately repeated toggle states, and
unrelated update drift. Use fixed page-major ordering in all arms.
The root price includes index and encoded header lanes; base database
bytes are deliberately excluded. No production format, security
change or live-WAL rewrite.

| Page size / shape | Same tight group count: joined / split retained B | One extra page: joined / split retained B |
|---|---:|---:|
| 4 KiB toggle | 113,482 / 81,457 | 147,167 / 105,831 |
| 4 KiB drift | 219,141 / 218,764 | 244,548 / 244,136 |
| 16 KiB toggle | 838,866 / 837,763 | 656,588 / 655,585 |
| 16 KiB drift | 841,616 / 840,456 | 664,400 / 663,403 |

At equal group count, 4 KiB toggle saves 28.2% retained and reuses
31,730 bytes across epoch roots; joined reuses none. The first cold
archive is larger with the split, and drift barely changes. Initial
unmatched 16 KiB comparisons looked 21–22% better, but almost the
entire gain came from permitting four pages instead of three per
extent. Equal-group header separation changes <0.2% and shows no
cross-epoch reuse here. Better evidence against blanket header
splitting than a favorable single comparison. Salts make original
header compression sizes vary slightly across runs.

Reproduce: `python3 lr994/screen.py >lr994/results.json`.
