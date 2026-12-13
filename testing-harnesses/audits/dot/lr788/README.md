# LR788: bounded locality in digest-ordered bundle scans

[RubikFS, FAST 2026](https://www.usenix.org/system/files/fast26-huang.pdf)
changes persistent layout; [MAIO, FAST 2026](https://www.usenix.org/system/files/fast26-liu-yubo.pdf)
uses known file-offset templates; [Lillibridge et al., FAST 2013](https://www.usenix.org/system/files/conference/fast13/fast13-final124.pdf)
use future requests to bound the restore working set. Here I kept the
ZeroS3 store layout and canonical digest order fixed and priced reordering
only within an in-flight window. This differs from all three designs.

Native packed inventories from current curl and CMake release members:

| Lookahead / max gap | curl reads / bytes | CMake reads / bytes |
|---|---:|---:|
| Separate record spans | 904 / 3,308,749 | 2,848 / 5,541,185 |
| 64 / 0 | 903 / 3,308,749 | 2,848 / 5,541,185 |
| 64 / 4 KiB | 771 / 3,544,507 | 2,586 / 6,065,115 |
| 128 / 4 KiB | 654 / 3,690,295 | 2,345 / 6,492,378 |
| 128 / 16 KiB | 353 / 6,405,588 | 1,565 / 13,923,590 |

Actually read and decoded all 3,752 records in each of two configurations
(64/0 and 128/4 KiB), checked every header and digest, and compared results
byte-for-byte with normal CAS reads. The same checks passed under race.
Bytes are record-range bytes requested, not disk traffic or remote GETs;
no applied request scheduler or timing win is claimed.

The current 64-slot window offers effectively no zero-overfetch coalescing.
Taking larger gaps buys calls at appreciable byte cost, and widening the
window can worsen buffered output head-of-line waiting. No default change.
