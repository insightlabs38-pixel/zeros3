# MA2265: Subpage zero tiles transfer to real SQLite index builds
Same genuine database histories and SHA-256s as MA2262. Compare two identical
stock arms, 4096/1024/256-window exact tiles, five complete order rotations
on a filled and a zero-heavy generated database. All 50 real stage receipts
have identical native catalogs/runs/restored bytes and identical source
requests/verification length within each case. No new format.

| Fixture | Tile | Elided bottom-k windows | Whole CPU vs stock A / B | Remaining wall vs A / B |
|--|--:|--:|--:|--:|
| Zero-heavy SQLite | 4 KiB | 28,620 | 0.938× / see raw | 0.932× / see raw |
| Zero-heavy SQLite | 1 KiB | 16,268,274 | 0.624× / 0.641× | 0.487× / 0.496× |
| Zero-heavy SQLite | 256 B | 27,663,420 | 0.384× / 0.424× | 0.156× / 0.157× |
| Populated SQLite | 1 KiB | 6,138 | 1.072× / 0.969× | 1.045× / 1.029× |
| Populated SQLite | 256 B | 10,710 | 1.061× / 0.936× | 1.075× / 0.986× |

Remaining wall excludes timed source read and content hashing, but still
includes catalog/run assembly and persistence. Identical filled-stock
arm B/A was 1.123× CPU and 1.090× remaining elapsed, so fixed dense changes
do not establish an improvement and are ambiguous against that noise floor.
Both small tiles beat either stock arm in all five sparse pairs, whole CPU
included. The 4 KiB tile remains nearly unable to fit authenticated all-zero
windows inside ordinary zero-heavy pages. Test a bounded sparse-data probe
and filled controls on the newer source baseline before choosing any patch.
