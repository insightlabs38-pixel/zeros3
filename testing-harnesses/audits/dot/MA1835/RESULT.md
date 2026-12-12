# MA1835: Reuse the decoded bytes only for exact plain transport verification

Native DF79, ordinary compression-enabled hot repack preserving existing
independent DEFLATE payloads. Decode through the very same exact-length,
full digest-checking function, supplying private scratch for 16–256 KiB
logical chunks. The verified decoded view is discarded; the disjoint
original encoded payload is still staged and verified at publication.

Three interleaved pairs per fixture (96 text objects, then 96 slices of
Go compiler source). Synthetic text median allocation 19.12→18.12 MB
(5%), Go-derived 27.38→19.90 MB (27%). Go-derived paths verified 7.49 MB
of logical chunks using 196,608 B of scratch allocations. Median elapsed
times were lower, but pairs were noisy; no throughput claim. Transported
190 and 199 records, respectively, with identical stored bytes and
output-byte counts in every pair. All 36 signed post-reopen ranges matched.

This is a test-only patch with reusable storage on per-worker compressor
instances. A clean patch must discard scratch when returning a worker to
the shared pool, and repeat exact/race checks. Reproduce against pinned
DF79 using the adjacent Go experiment and generator with LR596 corpus.
