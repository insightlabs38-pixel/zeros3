# LR776: price exact-source roster sharing before changing the wire

The remaining full source describe must retain ordered
digest/length rosters. Explore grouping exactly identical
rosters, distinct from destination omission, as well as
an all-chunk dictionary. Run the model on the captured
LR735 curl and CMake release reference lists. All test
outputs are reconstructed and compared byte-for-byte to
the original descriptor model. These are modeled envelopes,
not native wire lengths, CPU, or storage claims.

Twelve exact CMake aliases used 741 KB full, 64 KB shared
whole roster, or 95 KB with a per-chunk dictionary. Actual
distinct release rosters were 164 KB full: whole-roster
sharing did nothing, and a chunk dictionary was marginally
larger. A synthetic partial-overlap control favored the
dictionary (158→49 KB) but a unique-tiny control did not.

Favor a cheap gate for large exact duplicate rosters before
investing in a feature. Whole-object identity alone does not
prove equality of the ordered chunk list. Compare lists
before sharing, preserve original objects' own metadata,
use only bounded references, and do not mandate a new
wire format on the strength of this model.
