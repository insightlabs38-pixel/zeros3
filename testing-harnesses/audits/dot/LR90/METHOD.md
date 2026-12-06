# LR90 screen: compact verified sidecar projection

Hold wire format, wire-byte cache charge, SHA check and payload provenance
constant. Compare the 40-byte loaded row containing a Go slice with a raw
authenticated-directory search plus one uint32 absolute data start every
1/8/32 rows. Each projection scans at most stride−1 encoded lengths for
a hit; misses do no prefix scan. Construction checks every original row.
Huge byte buffers fall back to the original row representation.

Frozen first screen: parse/hit/miss matrix crosses 16, 512, 8,192 and
65,536 rows; short and mixed payloads; uniform/Zipf hits and near misses;
four process orders. Separately retain many encoded-buffer-shared indexes
after GC to isolate parsed metadata, not wire bytes. The engine fixture
uses offloaded native raw and DEFLATE packs and separate LZRC fixtures.
Use a same-loop original-row ablation to distinguish storage layout
from eliminating the two-way comparator in the current implementation.
