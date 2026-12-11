# MA1667 | Qualified bounded reservation for the first plain listing page

Engine pin: `6f3505b4ce112793e6ea6245bd2485b0f8933416`, source blob `4eda202b6796f965c3d532772ecff10648ae3a61`.

Reserve at most min(1,000, requested count, snapshot bucket count) for a plain first page only. Prefix, delimiter, continuation, missing bucket and empty-result behavior are unchanged. The cursor string, decoder, descriptor lifetimes and on-disk formats are unchanged.

MA1665 measured about 35 KiB less cumulative allocation per signed 1,000-entry response, with no credible CPU speedup. Base and suffix rows, grouping and pagination remain exact. Fifteen focused tests, fourteen race tests and both Linux builds passed. Only the source seal was regenerated; the producer checksum table was unchanged and zero-fuzz application reproduces the tested source.

The separate slab, cursor and descriptor window changes are not included. Use this patch by itself for the modest allocation improvement, not as a throughput claim.
