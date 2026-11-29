# DF4 checkpoint

Status INTEGRATED, research branch. The [report](README.md) and raw receipts
preserve frozen confirmation, physical transition and safety evidence.

## Contribution

The callable verified replay tier combines bounded active sharing with LRU
and exact range hits on previously verified bodies. It is enabled explicitly
at server setup. Sparse misses use the ordinary range reader. The cache
retains its byte charge through slow readers and uses journal-backed
identity, current representation root and cache invalidation generation.

## Evidence

- Two independent runs on libuv and Ninja completed 258,048 signed
  requests without a recorded failure. All 72 paired maintenance operations
  completed. Median candidate CPU versus whole-only LRU was 0.65 on libuv
  and 0.36 on Ninja. Individual libuv class tails sometimes favored LRU.
- The integrated implementation and frozen prototype completed another
  28,672 signed requests without a recorded failure. The native to
  prototype CPU ratios were 1.07 and 1.01 respectively.
- Libevent's warm transient body was close to direct CDC for whole-read
  CPU. Native direct conversion consumed extra retained space. Restoring
  the compact plan wrote 20,234,240 B.
- Deferred finalization reduced conversion and finalization writes by
  1,818,624 B in the snapshot-expiry test, with 4,096 B more allocated at
  the pruned direct endpoint.
- Signed scope, eviction, cancellation, fresh reads following Verify,
  damaged-program reporting and peer repair passed. The focused race
  run, four revert interruption cuts and the single-file build passed.

The transient tier is specific to eligible DEFLATE translations. The
evidence supports offline placement decisions priced with migration and
expiry. The more complex admission prototypes remain in research tests.
