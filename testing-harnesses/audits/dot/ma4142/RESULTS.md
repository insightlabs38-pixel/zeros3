# MA4142: footer hits do not need per-column replay state

Three pinned writer outputs, real footer/frame, typed page and whole
byte reconstruction. State initialization, component reads and
charged work otherwise held fixed. All three exact normal/race.
The second geometry extends the parsed in-memory unused-column array
to 768 entries, not an actual on-disk wide-schema file.

| Fixture, 48 footer reads | Stock allocated | Lazy columns and compressor | Geometry |
|---|---:|---:|---|
| Brotli and LZ4, each | 749,184 B | 710,784 B | actual 8 columns |
| Nested | 188,928 B | 174,336 B | actual 2 columns |
| Brotli and LZ4, each | 3,470,976 B | 710,784 B | 768 modeled columns |
| Nested | 2,934,528 B | 174,336 B | 768 modeled columns |

Most potential benefit comes from not touching the unused column
states. Real narrow fixtures save about 5–8%; modeled wide
footers save 80–94%. Once page reconstruction needs that state,
memory is approximately unchanged. Ordinary timings vary outside
the modeled wide-footer cases. [MA4162](../ma4162/PLAN.md) reuses
the exact factors on actual files from a pinned wide-schema writer.
Do not infer repository workload width, broad time savings, or
a default from the synthesized row table.
