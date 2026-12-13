# MA2835: compact ordinal index lookup has a real cost

Existing native index rows, fixed 43-byte rows and 32-row anchor groups
decoded every row exactly on both physical V2 raw packs. Full digests
were checked before timing. All paired checksums agreed. The figures
are cached-buffer ordinal decode only, not digest search, GET latency,
or remote traffic.

| Fixture | Fixed point CPU | Anchored point CPU | Fixed scan CPU | Anchored scan CPU |
|---|---:|---:|---:|---:|
| 4,096 records | 1.142× | 11.452× | 1.127× | 1.026× |
| 210,434 records | 1.231× | 5.798× | 1.029× | 1.006× |

Sequential anchors carry the preceding offset and cost little, but a
point query has to sum sizes inside its group. [Window accounting](../lr806/window-results.json)
also prices that split lookup. Hold the format variants. The promising
next control is a directly addressed aligned row, especially an
all-raw arm that does not need to encode logical length or codec.
[Paired results](raw/summary.json).
