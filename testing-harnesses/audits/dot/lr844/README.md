# LR844 · Split hot/cold full tags after the packed-cell loss

MA3051's interleaved six-byte cells kept exact decisions and saved
25% build allocation, but controlled-edit lookup was often slower.
Keep 24-bit position plus eight tag bits in a four-byte hot column;
read the remaining 16 tag bits only after a low-tag hit. This retains
full tag semantics at build and match, unlike truncating during build.

Hosted replay on the first 64 KiB of two actual libarchive releases,
as archived and unpacked: 131,042 probe windows, with exact occupancy
and tag decisions. The high column was consulted in 0.12% and 3.78%
of probes. Distinct modeled lines fell from 28,583 to 16,235 (archive)
and 17,266 to 12,687 (unpacked) versus eight-byte slots; table bytes
still fall 25%. These are modeled accesses over sampled key windows,
not actual cache hits or CPU time. MA3061 tests the exact layout
natively. Keep ReaderAt and recycled wide-table paths unchanged.

Run `node lr844/probe.mjs lr803/fixture/{libarchive-3.8.7,libarchive-3.8.9}.tar.gz`.
