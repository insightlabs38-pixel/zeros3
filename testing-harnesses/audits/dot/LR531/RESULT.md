# LR531: fewer rows per metadata leaf can use more physical storage

One full 1,024-row multipart leaf is 36,872 bytes, eight bytes
beyond nine 4 KiB blocks. A 1,023-row leaf fits. In an isolated
content-addressed Python model, materialize the same 32,768
reference entries, exact hashes and whole reconstruction. Count
allocated file bytes from stat after fsync, including leaf and
index files, excluding directory metadata and device behavior
beyond allocation. All versions in each lane are retained.

| Retained sequence | Width 1,024 bytes | Width 1,023 bytes |
|---|---:|---:|
| One version | 1,314,816 | 1,187,840 |
| Four point edits | 1,495,040 | 1,351,680 |
| 1-row prefix inserts | 2,723,840 | 2,457,600 |
| 1,023-row prefix inserts | 2,756,608 | 1,310,720 |
| 1,024-row prefix inserts | 1,449,984 | 2,568,192 |

The smaller width saves about 10% on the single version, but
uses about 77% more with appends aligned to the old leaf width.
Exact physical allocation changes mostly because reuse of
unchanged leaf bytes depends on boundary alignment. The aligned
inserts are deliberate sensitivity tests, not production traffic.
Using another width with the current header would conflict with
the decoder's leaf/index geometry. No format change selected.
