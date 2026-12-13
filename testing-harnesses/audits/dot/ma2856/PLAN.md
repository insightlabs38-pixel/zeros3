# MA2856 — Reuse locator identity header/footer scratch

Separate the packed-file identity decoder from ownership of its temporary
header/footer buffers. In one serialized `locRunSet.bind` call, reuse a
single word-aligned byte array for both sequential reads and successive
files. Do not reuse it across loaders or goroutines. Keep identity caching,
ReadAt calls/offsets, header-first fallback and all checksum comparisons
unchanged. Compare stock parsing, one-buffer allocation and bind-local
reusable scratch as separate arms.

Use exact native 4,096-file inventory and real archive packs, price warm-
identity controls where the buffers should never be touched, and retain
stock behavior on read errors and both pack versions.
