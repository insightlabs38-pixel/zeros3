# MA521 complete: short reads can use a much smaller segment materialization

1,152 matched pairs (2,304 exact original/projected reads), six authentic native layouts produced by DuckDB and PyArrow. Replayed identical ranges and identical RangeStats using the existing decoder from a projected view of a fully parsed recipe. All full validations, source roots and recipes were unchanged.

Conservative 4 KiB p95 segment slot accounting, including one hypothetical full prior dictionary slot per column:

| Native file | Current segment backing | Conservative projected bound | Difference |
|---|---:|---:|---:|
| HAR561 plain | 341,696 B | 171,152 B | 170,544 B |
| Gisette 256 plain | 311,904 B | 79,344 B | 232,560 B |
| Gisette 1024 plain | 1,245,792 B | 312,816 B | 932,976 B |
| Gisette 1024 Snappy | 1,245,792 B | 317,984 B | 927,808 B |

The narrow HAR16 and moderate HAR128 controls have much less room. All sampled exact dependencies in this corpus were covered by retained output segments; it did **not** exercise an earlier dictionary outside the range. Before qualifying a native reduction, add independent real dictionary-produced fixtures and force candidate windows into data pages with preceding dependencies. These are array capacity bounds, not measured heap or CPU savings. Continue parsing and validating all metadata.
