# MA1586: paired prefix hash through the actual journal cursor

DF73/74, both arms with MA1583 scratch sizing. The test-only arm
fuses the proofs when offsets share one partially read final hash
block that starts after any seal. All existing frame boundary and
proof comparisons are still performed. Five interleaved pairs,
four cursor requests per lane/arm/pair: 120 exact results.

| Actual history | Prior/current offset | Median CPU ratio | Median wall ratio | Median allocation ratio |
|---|---:|---:|---:|---:|
| Fresh short | 52,352 / 61,928 | .983 | .990 | .924 |
| Checkpoint, 1,450 initial PUTs | 486,818 / 496,422 | .878 | .825 | .882 |
| Sealed range, control | 64,322 / 73,898 | 1.039 | .992 | .992 |

The sealed arm skipped fusion in every call. The short fixture
shows essentially no extra response-time gain beyond scratch
sizing. The checkpoint lane saves ~12% allocations consistently,
but one of five CPU pairs was 54% slower. The isolated-stage 2x
does not transfer to public cursor latency. Require independent
multi-megabyte history holdouts before selecting a guarded patch.
