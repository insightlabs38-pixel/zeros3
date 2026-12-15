# MA3588: copy only emitted multipart prefixes
Current MA3558 read path. A substring can look up group
membership without per-upload allocation, but kept in a
response it aliases its entire long key. Clone only on
emission, retaining as many small strings as emitted groups.
Test-only pointer check established the difference directly.
Both variants accounted for 48 signed comparisons per lane
including URL encoding, long Unicode keys and late markers.

Emitted-only clone vs both stocks at 16,384 rows:
- Dense 4.83 -> 2.86 MB per five calls, all pairs; elapsed mixed.
- Late dense 1.51 -> 0.77 MB, elapsed lower in all five pairs.
- Flat unchanged allocated bytes; nearly unique 2.88 MB
  unchanged and about 1–2% slower than the median stocks.
No new group index or same-work generic time claim.
MA3592 qualifies a clean optional variant with MA3558.
