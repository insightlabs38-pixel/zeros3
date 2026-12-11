# MA1405: size verification scratch to validated pack entries

Native direct full proof on three real rewritten fixtures. Instead of at most two buffers at CAS's global maximum record size, choose each capacity from the validated index (stored maximum, and logical maximum for coded entries). All header, digest, codec and body checksum checks remain unchanged. Both arms verified identical pack IDs and entry lists in each round.

| Fixture | Packs per round | Allocated bytes | Paired median proof time | Sized faster |
|---|---:|---:|---:|---:|
| Small dense records | 9 | 6.50→1.77 MB | 19.19→16.84 ms | 6/7 |
| Large coded | 3 | 4.91→3.75 MB | 69.28→67.81 ms | 5/7 |
| Large raw | 3 | 4.02→3.62 MB | 30.51→30.83 ms | 2/7 |

All allocation comparisons favored sized scratch. Native fixtures passed deep object verification before the measurements. These are direct proof reads, not total repack duration. Keep per-record authentication and report error behavior unchanged; compare against borrowed buffer windows separately before choosing the clean patch.
