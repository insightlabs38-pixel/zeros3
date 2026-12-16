# DF114: compositional reconstruction and exact canonical graphs

Owner df114-0849106653f2, standalone after DF112/DF113 (baseline research/next 748c359b). Corpora: dev d-gemj
(nokogiri-java gems, the F39 reproduction); held-out, named in STATE before fetching: h-pb (google-protobuf
x86_64-linux gems), h-jetty (jetty-home 12.0.39-42 tar.gz), h-xfmt (jetty-home 12.0.41/42 .zip beside the same
tar.gz). Unit and lifecycle tests use generated gem-like wrappers (labeled). Lab: code/ (tag df114lab).

A. Cost map at the pin (measured, raw/). Selected nested shapes: d-gemj and h-pb default keep the gem as concat >
gzip > concat (repDerived framed members); h-jetty strong as gzip canonical over a delta whose base is a splice
of 121 jar ZIP reps; h-jetty default is plain CDC. Any range of a concat with a derived member fell back to whole
reconstruction: 4 KiB p50 376 ms (d-gemj), 88 ms (h-pb); a delta over a concat base read its base whole (h-jetty
strong 94-98 ms per 4 KiB). Concurrent 4 KiB reads: 909 ms (d-gemj), 120 ms (h-jetty strong).

B. One composed range traversal (zeros3.go concatTreeRangeReader) replaces the opt-in unframed tree path and
its ZEROS3_CONCAT_TREE_RANGES toggle: overlapped members only, framed prefix/zero padding, nested concats
recursively, other children through their own range readers (gzip/zstd seek, ZIP, splice), one shared
decodeWork budget across all levels, cycle/depth via repEnv.load, geometry checks (mis-sized frame, missing
branch) as errRepMismatch, decline to the whole path when a child cannot seek. The gzip and zstd seek index is
now built at every depth (the feature fence repRootReplay already covers nested reps). readSeek composes a
concat delta base for bounded ranges (<= 1 MiB; unbounded reads keep the whole path: composing every read
raised h-jetty whole alloc 2.1 -> 3.9 GB). Warm p50, every read byte-exact, interleaved with the pin:
d-gemj 4 KiB 376 -> 3.1 ms, edge 334 -> 6.3, serial 64 KiB 323 -> 4.2, conc4 909 -> 5.0, store +8 KB,
optimize CPU 44.5 -> 35.3 s; h-pb 4 KiB 88 -> 8.6 ms; h-jetty strong 4 KiB 98 -> 5.2 ms, serial 97 -> 9.1,
conc4 120 -> 6.5; whole reads unchanged (alloc included). h-pb strong (splice) and CDC controls unchanged.

D. Pricing and repeated work. touch() now charges gzip/zstd replay of codec children nested under concat members
(concatCodecSegs/rgCodecSegsUS), which the planner priced as free copies. Held-out h-pb default replans from concat
reps to pins + delta: disk 4.27 -> 4.55 MB (+6.5%), 4 KiB 8.9 ms -> ~20 us, whole 87 -> 2-3 ms; d-gemj keeps its
reps (raw/heldout-*, gemj-builds). ZIP batches now load one read-ahead window holding their exact plaintext span
(zipAhead.cover); the one-byte probe let concurrent entries move the window back and forth, and over an
expensive body each move re-produced the base: 15 loads / 234 MB for 76 MB plaintext, 2024 inner jar range calls
vs 490 (raw/xfmt/counters.txt). Zip whole from the combined store 3.07-3.30 -> 1.49-1.63 s, CPU 17 -> 8 s, alloc
7.0 -> 2.9 GB; zip-only and ranges unchanged (interleaved A/B, raw/xfmt/reads-ab.tsv). Repeated 4 KiB reads cost
a first read each (rep 4.3 ms d-gemj, 5.6 ms h-jetty): no cross-request window reuse (see IDEAS).

C. Cross-format identity (h-xfmt, raw/xfmt). The tar.gz and zip carry the same 588 files byte for byte. Strong
already shares them across encodings: the zip's ZIP canonical body becomes a delta over the tar's splice
canonical; tar.gz+zip 30.61 MB vs tar.gz alone 30.03 MB and zip alone 31.65 MB (logical 141 MB). The residual
0.58 MB (1.6% of the zip alone) bounds what any further layout or component identity could save on this pair,
so no new identity mechanism was built (negative by bound). Default keeps the tar.gz opaque (CDC) and shares
nothing: 109.2 MB. Cost of sharing: zip 4 KiB 4.1-5.2 vs 3.3-3.8 ms, whole 1.5-1.6 vs 0.9-1.1 s (after the ZIP fix).

E. Lifecycle. TestAuthorityDF114ComposedLifecycle (forced rep of three gem-likes): seek feature raised before
publication, ranges served without whole reconstruction, reclaim/reopen/verify -deep, transfer refused to a
peer without the seek feature, sibling delete, replan, reopen. Lab TestF39Delete on h-xfmt strong: deleting the
tar.gz keeps the shared splice canonical as the zip's transitive base; compact, exact whole reads, verify -deep.
Tests: TestDF114ConcatComposedRanges, ComposedGeometry, ComposedDecline, ConcatReadPrice, ZipAheadCover,
FuzzDF114ConcatRange; targeted race on the composed and ZIP concurrent tests.
Not changed: splice whole pricing of zstd SST members (DF112 IDEAS; still behind the SST zstd admission bound).
