# MA102 method
 
Baseline is pristine closed DF41 plus measured MA100, MA101 and LR59 patches. Review advances contiguous source coverage through DEX parse and semantic identity constructors, then follows downstream sorting and encoding callsites only. Existing tuple/tag digests, object bytes, read validation and descriptor structure remain unchanged.
 
- Reuse one checked identity permutation in the encoder; the duplicate check runs at the same point in the build with its original unsupported wrapper and text. The prefix builder already accepts a caller-owned permutation from MA100. Decoder order and wire semantics are untouched.
- DEX map offsets are verified strictly increasing before partition construction. Extent creation and gap insertion check overlap and emit spans in file order. The old final stable sort is therefore redundant; allocation changes preserve exact partitions.
- The 256-byte path is intentionally guarded by both the exact concrete in-memory reader and equal declared extent. It does not apply to generic ReaderAt, file, network or shim readers. Profile the generic reader separately; test exact mapped partitions against both concrete and measured generic paths. Full native encode includes the usual verified reconstruction output.
- Observe phase callbacks separately from ordinary Go benchmarks. Stage memory sampling may perturb elapsed time, which is why direct stage medians are not per-request latency results. Independent geometry and fixed-hash controls are preserved.
