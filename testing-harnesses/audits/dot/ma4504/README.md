# MA4504: real pack allocation retains the sub-leaf tradeoff
Exact existing concat roots and their actual components go through the unchanged native pack sink, with explicit pack-only floor. Read every full object back through ordinary on-disk CAS after reopening. The exact outputs, pack counts and ext4 allocation match ordinary/race across three widths, three histories and both raw/compressed pack settings. This is an isolated CAS exercise, not a published Vortex object or a replacement for live-store CDC.

| Compressed retained fixture | Whole leaf | 1 KiB | 4 KiB |
|---|---:|---:|---:|
| One field edited | 1,658,880 | 1,843,200 | 1,691,648 |
| Scattered edits | 3,256,320 | 1,994,752 | 2,220,032 |
| 256 rows appended | 3,334,144 | 2,060,288 | 1,880,064 |

For append, 4 KiB uses 43.6% less retained allocation than whole-leaf here, with 1,728,512 current-only versus 1,712,128 (+16,384 bytes). For scattered updates, 1 KiB is cheaper than 4 KiB; for one edited field, whole-leaf still wins. Raw packs show the same choices. The native objects are reconstructed from actual published packs, but are not user manifests or authority bodies in this fixture. No claim about route latency, production adoption or how unaided CDC would retain these components.
