# LR861 · Wide hashless boundaries: a matched-size ZeroS3 test

[WideCDC, FAST 2027 prepublication, §§4–5](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-udayashankar.pdf)
widens overlapping extrema; the paper's throughput implementation
is vectorized. Its [DedupBench artifact commit](https://github.com/UWASL/dedup-bench/tree/51208ae8223cf7eb110121dab62bd14b53073720)
uses very different byte and word RAM search windows even for its
nominal 8 KiB setting. A comparison at identical raw parameters
would not match the amount of metadata or actual boundary density.

Independently implement portable WRAM-style extrema for 1/2/4/8-byte
overlapping positions and verify a high-byte gate against a complete
scalar scan. Preserve ZeroS3's 16 KiB/256 KiB limits in this variant.
Freeze the window per width using only one early curl tar segment
to match the actual DF95/96 Gear average; then check five later curl
release tars and three libarchive holdouts, with no retuning.
Report actual mean size, unique payload bytes, chunk count, p95 and
max-size fraction. This is chunk-boundary/dedup evidence, not a
reproduction of the AVX-512 throughput or stored pack economics.

The artifact's nominal 8 KiB RAM presets use 7,936 and 128 bytes
for the byte and word search windows respectively. Our test chooses
new windows under ZeroS3's limits and implements bounded scalar
lookahead, so results are not a parser-identical rerun of DedupBench.

Interpretation gate: do not attribute footprint differences to the
boundary rule on any holdout where its measured mean chunk size
differs by more than 10% from Gear. Uncompressed release tars
also cannot settle the preprint's structured-map/Redis findings.
A separate structured snapshot panel would need its own training
prefix and independently verified holdout, not tuning this one.
