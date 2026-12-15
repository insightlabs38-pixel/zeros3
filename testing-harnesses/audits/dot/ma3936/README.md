# MA3936: metadata-row scratch lifetime, isolated from the prefix patch

Compared stock, retaining the previous-key buffer per leaf/internal
page at zero length, and also sharing it with builder order checks.
All arms produced identical keyed roots and encoded pages, including
a forced leaf flush, duplicate/out-of-order refusal and reused
caller-owned input. Ordinary/race and checkpoint/snapshot checks
passed. Measure complete tree builds, nine interleaved rotations.

| Fixture | Stock bytes | Retention only | Retention + sharing |
|---|---:|---:|---:|
| Repository root (377 keys) | 130,288 | 129,944 | 129,768 |
| 4,096 / 64-byte shared field | 1,032,184 | 1,027,744 | 1,027,384 |
| 4,096 / 512-byte shared field | 1,379,792 | 1,335,752 | 1,335,176 |
| 4,096 / 3,500-byte shared field | 5,655,072 | 4,860,688 | 4,856,352 |

Retention saved 14% in the extreme control but about 3.2% at
512 bytes and almost nothing on short repository paths. Its
512-byte median elapsed regressed slightly (6.15 → 6.36 ms);
sharing adds little allocation benefit and changes alias lifetimes.
Hold both as general patches, particularly sharing. Test retention
only on diverse actual namespace shapes and mixed short/long keys
before composing with the qualified prefix scan.
