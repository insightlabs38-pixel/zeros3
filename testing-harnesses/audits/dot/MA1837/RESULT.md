# MA1836–MA1837: Deduplicate verified matches when checking dictionary coverage

The current feed appends a context position once per confirmed occurrence.
The bitmap prototype lets one worker claim a position after exact byte
comparison, so all merge work lists combined contain at most one copy of
each context position. A second arm avoids later feeds once every context
byte is covered; it does not avoid decoding or checking the source
records. A third groups identical 16-byte windows by an exact key first.

Three rotated comparisons, timed construction plus concurrent coverage.
The 16 Go-source windows, absent-byte control, joint-only witness and
repeated record control all agreed on the decision and byte bitmap (48
checks here; MA1836 independently repeated the first three arms).

| Fixture | Stock median allocation | Bitmap + full flag | Exact groups |
|---|---:|---:|---:|
| Go-source coverage | 13.72 MB | 0.52 MB | 0.58 MB |
| Go-source / unavailable bytes | 13.72 MB | 0.52 MB | 0.58 MB |
| Repeated text | 313.68 MB | 0.20 MB | 0.20 MB |
| Joint only | 0.13 MB | 0.13 MB | 0.13 MB |

The repeated-text helper had roughly 7.1 ms median for bitmap/full and
1.5 ms for exact groups, but the latter costs 12–13% more allocated bytes
on the two source-derived controls and had no consistent time edge
there. These are helper results, not end-to-end repack numbers. The
native preset consolidation benchmark is separate and comes before
selecting a clean implementation.

Reproduce with the included two generators (position bitmap, then
optional exact groups), adjacent launcher and Go test on pinned DF79.
