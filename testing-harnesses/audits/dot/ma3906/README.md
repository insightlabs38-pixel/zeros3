# MA3906: one stamp for the qualified CAR memory changes
This composition includes only deferred CARv2 trailer construction
(MA3838), bounded cold table reservation (MA3856), varint-width
scratch removal (MA3864), and appending CID into existing whole/range
output scratch (MA3888). It leaves smaller output-clipping policy,
index sorting, cross-base routing/reuse and remote prediction out.

Five ordinary and four race groups exercise public exact clips and
whole signed bytes, native small/large cold parser, exact varint
widths, intended parsed-table memo ownership and producer identity.
Both Linux builds and forward/inverse are local gate receipts.
No format, read-cache budget or default policy changed.

Use this composition rather than stacking individually stamped
patches. Measured improvements for the components remain the
separate receipts; this pass qualifies coexistence and makes no
additive speed or peak-RSS assertion.
