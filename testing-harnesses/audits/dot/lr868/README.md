# LR868 · Two-level layout for exact snapshot key lookup

[Two-level massive string dictionaries, Information Systems 2025](https://doi.org/10.1016/j.is.2024.102490)
separates compact blocks from their index for exact membership and rank.
[Random Access in Grammar-Compressed Strings, ICALP 2026](https://drops.dagstuhl.de/storage/00lipics/lipics-vol374-icalp2026/html/LIPIcs.ICALP.2026.86/LIPIcs.ICALP.2026.86.html)
shows why small encoding alone does not imply cheap random access.
We tested a narrower transfer: point keys are relative to an immediately
accessible block anchor, not dependent on earlier rows.

SHA-256 verified official archives supplied 4,574 curl, 1,683 libarchive,
and 29,126 CMake names. Three encodings matched 233,806 exact hit/miss and
insertion-position probes **per encoding**, including opaque controls.
Against a flat arena with 32-bit offsets, the eight-row anchor cut
encoded bytes 51%, 50% and 48% on the real families. The opaque control
grew 0.4%, and 32-row anchors were worse than eight on CMake/libarchive.
Reported stock key charge in the [receipt](raw/measurements.json) excludes
allocator rounding, and excludes UUIDs and checksums in both arms.

No lookup timing or native Go heap is claimed from this script.
Try the flat arena as a real signed restore baseline, and keep the
eight-row anchor only if it materially improves live heap without
a repeatable point-lookup penalty.
