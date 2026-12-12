# MA1963: A verified export manifest need not be parsed again

Use one complete validation in plan construction. Still read
and check the same bytes against the target manifest digest when
emitting them; only the duplicate parse is removed. Full, delta,
and changes-only native exports match both archive SHA and stats.

| 612 small manifests | Stock / combined allocated MB | Stock / combined CPU ms |
|---|---:|---:|
| Full | 3.04 / 2.14 | 7.03 / 6.16 |
| Delta | 4.36 / 3.17 | 8.52 / 7.19 |
| Changes-only | 3.79 / 3.04 | 6.90 / 6.13 |

Four rotated repeats, plus an independent wider-payload lane
whose byte-for-byte export stayed exact but had at most a few
percent CPU difference. The maintenance win is mainly metadata
work, not payload compression/storage.
