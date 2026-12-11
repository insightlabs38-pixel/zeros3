# MA1222: qualified exact-size raw read-index scratch

Select the maximum eligible raw record during the existing metadata
scan and allocate that scratch once for this index build. Compressed
tables and their payload output are untouched. Keeps the same full
pack/record SHA proofs, physical alignment, index bytes and wire.

The stock comparator matched all bytes on curl, Pingora and SQLite
raw packs and both DEFLATE/LZRC controls. Six paired repeated builds
again saved 48.1% raw allocation (3.375 → 1.753 MB). Compressed
allocation and raw CPU were essentially unchanged in the median.
No output pre-layout change or latency claim.

Six groups passed normally and with race, including 56 exact
signed short ranges each, real offload/recall, raw/DEFLATE/LZRC spans
and producer identity. Both Linux builds passed; ARM wasn't executed.
The independent DF69/70 patch reapplies with zero fuzz.
