# MA225: Assemble portable snapshot frames without the intermediate payload copy

**EFFECTIVE for allocation; selected audit patch.** Follows MA223's
negative row-copy result and [LR146](../LR146/README.md)'s copy isolation.
Use the standard Go encoder and a frame-owned append writer. Strip its
document terminator, write the original header, add the original CRC32C.
Leave the paged digest-only publication path and readers unchanged.

The 270 independently checked changes-only descriptor reconstructions
use three sizes, five edit shapes, rotating stock/candidate/stock arms.
All keys and frame bytes match stock and the base owner stays immutable.
At 65,536 rows, the five shapes save 15.20–15.25 MB cumulative heap
(about 13%) per reconstruction without changing allocation count.
Candidate paired wall ratios range from 0.960× to 1.048×; identical
stock A/A ranges 0.987× to 1.108×. This panel does not show a reliable
large integrated wall-time gain.

The warm serializer control uses 142,074 encodes across four sizes,
checks the last frame of each batch, and leaves Go GC on. At 8,192 rows
the candidate reaches 0.65× paired wall and 6.38 to 4.52 MB/encode
against 0.99× A/A; even the warm empty case (0.80×, A/A 1.03×) did
not reproduce the noisy cold empty regression. This is a serialization
result, not a disk throughput claim or physical storage saving.

54 input variations preserve wire framing or the identical encoding
error. A real 256 MiB payload boundary panel verifies identical complete
SHA-256 just below and at the limit and the same error one byte above.
Native: 58 tests passed, including the producer guard and unchanged
full/delta/paged compatibility; the pre-existing optional physical
scale case skipped. Focused race: 24 tests passed. Single-file build,
vet and zero-fuzz reapplication passed. Whole-repo suite not rerun.

Selected SHA-256:
`0341c4d2d7c6e0b806ea8f881cd89aa916db20adf838b869264249cb28c5a7da`.
Reproduce via [REPRODUCE.md](REPRODUCE.md).
