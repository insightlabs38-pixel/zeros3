# Native compact locator bucket bounds

LR815 suggests a memory win, but stock lookup probes two adjacent
uint32 boundaries and the compact form adds an indexed base plus
byte endpoints. A native locator must decide the trade. Use the
unchanged owner pack builder and persisted locator files; test the
same immutable files with stock/compact, 0/30/100% hit mixes, and
both single and 64-row batched lookup. Preserve exact digests, row
position, resolved descriptor, fetched row counts and file bytes.

Compact only already CRC-validated bucket tables; if any 16-bucket
block would overflow or the run is small, retain dense. No change to
fingerprint bits, crc coverage, format, read paths, or fallback
policy. Measure resident index bytes plus output CPU/elapsed; apply
no default suggestion if common hit/control lanes repeatedly regress.
The fixture footprints are bounded and all I/O stays local.

The same-binary stock arm executes the diagnostic bounds helper's
dense branch, not a separately built unchanged executable. This
isolates the compact representation, not its deployment cost.
Any selected candidate still needs an exact-owner native benchmark
before sealing. Do not infer a speedup from modeled cache density.

Record open allocation separately from the retained locator estimate.
The diagnostic temporarily holds the old dense table while building
the compact bounds. A retained-byte win is not an open-peak win.
If timing points to cache-line crossings, compare 20-byte blocks
with a cache-aligned or padded variant before broad adoption; do
not assume a denser byte count alone improves lookup speed.
