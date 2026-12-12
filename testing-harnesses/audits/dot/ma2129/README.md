# MA2129: integrated DF81 reader and sealed-journal portfolio

Apply from pristine DF81 commit
`4074ce8cc838b1dfee37962979978d1adcefa1ea`, engine
`35aa81b3156f777d4d929b35fd3ea93998caff60`. This folds the
qualified MA2118 reader/authority/journal/source portfolio and
the MA2128 seal reader/writer scratch portfolio into a single
tested stamped patch. It is not a third patch to stack on either
standalone bundle.

All persisted formats and logical bytes stay the same. It
retains exact dictionary fallbacks, offset widths, conservative
64-piece reserve, cache histories, short journal binding,
one-copy producer source identity, and right-size sealed
verification/staging buffers. No storage compaction policy,
durability or validation change.

The standalone benchmark reports own the per-workload speed and
memory claims. This is compatibility qualification for the combined
patch, not a new overall throughput claim.

Qualified engine: `08f64c37124be218bd8de1d9c2932630e26df7b8`; wide-offset test fixture: `e94c9ffeb7ff6e0edba7010c5b7e0e0d20f33bcd`.

Native candidate: 144 exact release envelope/layout rows, 54
exact signed lifecycle responses, 17 focused and 15 race groups.
Fresh pinned application and both Linux builds passed, including
windowed sharing, sealed reopen, concurrent seal and purge.
