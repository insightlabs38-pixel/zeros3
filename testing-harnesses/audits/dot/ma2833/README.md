# MA2833: full inventory reload did not confirm the isolated win

On actual 192- and 2,048-pack native fixtures, all 96 reloads kept the
same exact physical pack bytes, and all 96 signed ranges and independent
deep checks matched. Each matched arm ran four reloads, outside fixture
construction and the proof checks. The preflight that exposed an extra
manifest segment was corrected before accepting any pair.

Whole-reload allocation was unchanged. Median paired CPU was 1.383×
at 192 packs (one of six faster) and 0.875× at 2,048 packs (four of six
faster); wall-time signs likewise reversed. The isolated work is tiny
relative to the real load. No repeatable full-reload speedup was
established. Keep the precise [MA2832](../ma2832/README.md) no-op
filtering evidence, but do not present a reload optimization or add a
default based on this timing. [Summary](raw/summary.json).
