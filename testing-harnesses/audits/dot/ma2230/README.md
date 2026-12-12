# MA2230: Qualify reusing blocked headers when building read indexes

Apply `df81-remote-write-index-header-reuse.patch` to original DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`; engine `16a7c395863f6eecbc4744c0321f46a9b6e1a67f`. Skip the dictionary citation pass entirely when the pack has no dictionaries. Otherwise keep the block count from that header read rather than reading the same header again. The normal block decoder, verified bytes, pack proof, wire encoding and publication rules do not change.

As isolated in MA2227, actual ReadAt calls fell 996→732 on DEFLATE and 660→492 on cold LZRC, both with indexed dictionaries. Raw calls unchanged. The byte reduction was only about 0.1% because those calls were small headers; there is no whole-offload speed claim. The clean positive checks cover actual dictionary-free blocked records, comparing all 24 physical table slices at three alignments, plus dictionary-bearing packs and regular signed remote lifecycle. MA2233 separately tests the combined read and allocation improvement against a stock builder witness.

Qualification: 7 focused tests, 6 race tests, producer identity, zero-fuzz patch readback and both Linux builds.

Copy `ma2230_test.go` to the patched source root. Use MA2217's focus/race matchers with `MA2230LocalReadIndexBuildExact` in place of `MA2217OffloadApplyByteIdentity`.
