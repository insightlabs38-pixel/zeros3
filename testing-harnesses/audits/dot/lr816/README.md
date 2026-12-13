# LR816: nested CRC32C is measurable but not worth rewriting

[RFC 7143 §13.1](https://www.rfc-editor.org/rfc/rfc7143.html#section-13.1)
describes a fixed residue for correctly checked CRC32C units.
[zlib's combination code](https://github.com/madler/zlib/blob/develop/crc32.c)
illustrates the separate concatenation idea for CRC-32, not
ZeroS3's polynomial. For a fixed CRC32C frame prefix and payload
length, a correctly checked complete record has the same residue;
after independently verifying the full frame one can compare
against a precomputed expected residue. This remains a research
measurement, not an engine change.

| Intact native records | Both checks, ms/scan | Residue table, ms/scan |
|---|---:|---:|
| Short pins, 1,536 | 0.032 | 0.018 |
| Libarchive, 174 | 0.0072 | 0.0038 |
| Actual history, 56,832 | 1.236 | 0.726 |

All 58,542 native frames and scan checks matched. Table build was
0.044 ms. This checksum-only loop excludes reads, decoding and
whole verification; the largest paired median saving was
0.529 ms, versus roughly 70–95 ms whole verification on the
same history. No tested real frame exceeded the 512-byte table
limit, so no claim about large-frame speed. Keep both current
production checks and no new table or format.
