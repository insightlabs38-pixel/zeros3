# MA1866: Right-size header windows in the ordinary deep check

DF79 native deep Verify on top of private raw and DEFLATE read scratch.
Compare original header scanning, omitting a redundant physical sort,
sizing the window to the validated file extent, and both. The parser
already requires contiguous index order; headers are reached in exactly
the same order and checked against exactly the same entries. No check is
skipped, and the payload-verifying sealed scrub path is separate.

Three rotations per shape, 48 native runs. Every full Verify report and
all 144 signed after-check ranges matched.

| Data packs and record layout | Stock allocated | Both changes |
|---|---:|---:|
| 64 small raw packs, 1 KiB | 18.34 MB | 4.08 MB |
| 20 raw packs, 4 KiB | 6.33 MB | 6.32 MB |
| 20 DEFLATE packs, 4 KiB | 6.37 MB | 2.54 MB |
| 4 wide DEFLATE packs, 256 KiB | 2.88 MB | 2.88 MB |

The main win is right-sizing the allocation, not removing the sort.
Median process CPU for the small raw cohort fell 14.8→7.9 ms; wide and
small DEFLATE timings did not give a comparable gain. No device I/O
claim. Keep remote streaming separate in the clean patch.

Reproduce from DF79, MA1826/MA1857/MA1858 prototype source support, the
adjacent test and generator, and the LR596 source corpus.
