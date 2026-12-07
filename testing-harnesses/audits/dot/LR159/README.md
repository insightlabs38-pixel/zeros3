# LR159 complete: make compression earn an allocation boundary

**Promising codec pilot, no default.** A final stored DEFLATE block with the native 45-byte plan-cache envelope fits one 4 KiB allocation for raw data ≤4,046 bytes. Compare the existing level, stored ≤512 B, stored ≤4,046 B, and duplicate stock. A published historical corpus overlapped completely after deduplication, so we generated a new independent 54-entry optimizer holdout. Native plan-cache reader checks every original/new length, key, CRC and decompressed byte.

| Corpus | Entries eligible | Stock → stored logical bytes | Stock → stored ext4 allocation | Paired encode wall |
|---|---:|---:|---:|---:|
| Native development | 28/38 | 233,328→243,832 | 356,352→356,352 | .210× |
| Native holdout | 44/54 | 256,150→276,801 | 438,272→438,272 | .141× |
| Boundary controls | 12/16 | 22,366→31,362 | 86,016→77,824 | .612× |

File allocation follows actual fsynced ext4 st_blocks; logical written bytes increase. No claim about flash writes or other filesystems. 132 paired codec time groups, not optimizer wall. Runtime reuse and full optimizer cost remain separate (MA257 and MA258). No claim that changing the writer preserves static producer aliases.
