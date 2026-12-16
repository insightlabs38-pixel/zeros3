# LR990: physical SQLite WAL archive, with and without latest-page isolation

Write, fsync and reopen an experimental ext4 file with an actual
absolute extent-offset table, raw WAL header, and frame reorder
directory. Compare 64 KiB chronological, 64 KiB page-major, and
page-major keeping latest-per-page frames as separate records.
All eight synthetic SQL workloads produce real SQLite WAL files;
all 24 experimental whole reconstructions and counted positioned
reads recover original bytes. Latest batch shares each extent once.
Count bytes returned by positioned file reads, not device traffic;
read sizes below exclude the separately reported directory loaded at
open. No change to SQLite/ZeroS3 or natural default claimed.

| SQLite workload | Chronological / page-major / isolated latest, ext4 bytes | Latest batch source bytes in the same order |
|---|---:|---:|
| Scattered, 4 KiB | 1,929,216 / 454,656 / 573,440 | 381,295 / 393,012 / 131,873 |
| Scattered, 16 KiB | 7,032,832 / 2,637,824 / 2,715,648 | 194,134 / 233,087 / 129,489 |
| Recycle, 16 KiB | 1,155,072 / 946,176 / 1,056,768 | 328,924 / 308,995 / 171,434 |
| Append, 4 KiB | 307,200 / 262,144 / 376,832 | 306,508 / 244,202 / 234,468 |

The 4 KiB scattered control trades 26.1% extra blocks versus ordinary
page-major for 66.4% less latest-read source. The 16 KiB scattered
control adds 3.0% blocks and cuts latest demand 44.4%. Append at 4 KiB
takes 43.8% more blocks vs page-major for only 4.0% lower latest-read
demand; guard or decline isolation. The 16 KiB hot fixture already
puts its only latest page in a lone final extent, so there is no 
difference among arms. These are immutable archive cases for a future
database representation study, not live-WAL replacement or proof
of performance on user databases.
