# MA1895: Tombstone loading can preallocate both validated sides of the read

Pinned DF79. Four-factor probe: stock, size the input read when fstat
confirms the known byte count, reserve slots for decoded IDs after digest
validation, and both. Actual native publisher generated the files; each
read reconstructed every original retired ID in order. Fstat is only a
capacity hint and the input is still bounded by expected length + 1.

| Retired IDs | Allocated bytes/read, stock / input / output / both | Combined CPU/read vs stock |
|---|---:|---:|
| 32 | 1,592 / 1,592 / 1,472 / 1,472 | 4.70→4.40 µs |
| 4,096 | 88,376 / 69,256 / 54,976 / 35,856 | 58.10→30.57 µs |
| 131,072 | 3,590,606 / 3,058,576 / 1,589,824 / 1,057,808 | 3.78→1.72 ms |
| 524,288 | 15,280,576 / 12,684,176 / 6,799,936 / 4,203,536 | 20.32→5.95 ms |

Medians of four rotated repeats; measurements cover the tombstone reader
and equality check, not a complete similarity rebuild. Larger cohorts
are controlled synthetic metadata. The digest, order validation, and
publication format are unchanged. Clean targeted lifecycle tests follow.
