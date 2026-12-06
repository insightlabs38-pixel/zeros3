# LR133: Sparse persistent-cache storage and checksum locality

Measure actual ext4 allocated bytes, not only summed logical slot widths.
Compare native interleaved page plus 8-byte trailer, a dense logical side
file for trailers, and 64-page aligned stripes sharing a trailer block.
Preserve marker, CRC32C, page ordinal and exact payload checks. Cover three
page widths, high locality, sparse steady stride and randomized placements.
Check file-budget accounting before and after native reopen and invalidation,
and keep sync/storage effects separate from warm-page-cache read timing.
Treat split metadata as a disposable performance format experiment, not
authoritative durability or a production format change.
