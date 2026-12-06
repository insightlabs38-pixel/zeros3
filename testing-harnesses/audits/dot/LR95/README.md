# LR95: duplicate verified readers only help if the wait is different

The previous selected MA157 single leader remains the default.
A same-range hedge waited on the same upstream page in the shaped
fallback test. It doubled decode calls and saw one GET either way;
shared-delay median was 26.4 ms baseline versus 26.6 ms with a 2 ms
hedge. A deliberately private 20 ms leader delay was different:
the same hedge returned at 10.6 ms vs 28.9 ms but the losing reader
continued until about 21.9 ms. A loader-level failure control also
retained exact proof. It is not a proposal to replace native copy
fallback after an error.

A compact real fixture put both dictionary copies on the same
remote page, so a second-page lookup was impossible.
In a second verified pack with copies separated by four pages and
a slow first range, the independently verified alternate returned
in about 16–17 ms instead of 32 ms. The first request still drained
at about 32 ms. It made two GETs and read 38,979 bytes rather than
one GET and 16,384 bytes. Hedging the same dictionary range still
did not help. With a flat link, a late hedge usually did not fire.

Published artifacts are test/model code, not a new engine patch.
This is a shaped loopback mechanism test, not a production tail
distribution; the model sweeps merely illustrate common/private
delay and threshold effects. Promote no timeout or extra I/O policy.
