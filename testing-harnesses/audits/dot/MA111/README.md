# MA111: CLR slot order and count-only sizing

**EFFECTIVE on tested native CLR release operations.** Prefer the combined research patch. Wire bytes and published format unchanged.

| Whole operation | Baseline → final median, five processes | Allocated memory |
|---|---:|---:|
| Newtonsoft 13.0.4 decode | 72.27 → 62.23 ms | 25.17 → 23.97 MB |
| Newtonsoft 13.0.4 encode | 139.05 → 115.77 ms | 34.54 → 33.64 MB |
| Immutable 10.0.4 decode | 32.44 → 28.66 ms | 11.89 → 11.36 MB |
| Immutable 10.0.4 encode | 55.43 → 49.43 ms | 15.40 → 15.01 MB |
| Immutable 9.0.4 decode / encode | 33.95 → 28.80 / 59.02 → 51.32 ms | 12.03 → 11.50 / 15.74 → 15.35 MB |

- **Ordered scatter:** validates strictly ordered layout and fills the caller's final row order without changing original column-major reads. Falls back exactly for unstable geometry or a prefilled destination. Newtonsoft standalone table work 8.82→0.52 ms in-memory and 8.89→0.78 ms source-window. Typed stable sort alone gave ~2.89/2.86 ms and helps remaining sort phases. Whole decode improvement came from the combined sort work, not from scatter alone on Newtonsoft.
- **Body alias count:** strictly monotone prefix avoids a map; adjacent duplicate offsets keep their first owner. If offsets turn backward, seed a bounded map from the existing prefix. All 27,039 native method locations were monotone and distinct within each assembly. Newtonsoft sizing 373.9→23.3 µs and 295,928→0 allocated bytes.
- **Signature sizing:** reuse the same checked grammar without constructing a temporary slot list on count-only passes. Newtonsoft materialization vs counting 641.7→181.3 µs and 312,336→0 B; full decode alone saved 6,490 allocations. Emission still enumerates actual slots.
- Exact: 394,446 native table slots, 1,449 physical ReaderAt calls including injected failures, stable ties and short capacity; 187,668 CIL slots and 11,520 alias/budget controls; 49,704 authentic and 32,000 generated signature-mode comparisons; 138/138 ordered native representation cells. See raw qualification. No full historical root qualification claim.
- Shared-host decode ranges overlap on some fixtures; the reported median is not a server throughput claim. No disk allocation change. Patches preserve each independently priced option.
