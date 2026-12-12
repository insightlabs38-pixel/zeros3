# MA2099: avoid transient lists in the authority cut kernel

Pinned DF81 native cut logic. The candidate consumes each already
parsed frame length directly instead of making and scanning an
intermediate list. Independently, reserve a bounded upper estimate
for the emitted cut list on envelopes with at least 16 frames.
Controls: one-frame envelope, ordinary raw bytes, and empty input.
Every end offset matches stock exactly; the intact large fixture
reconstructs byte-for-byte before timing.

| Case | Stream alloc / time | Add reserve alloc / time |
|---|---:|---:|
| 512-frame envelope | .776 / .797 | .726 / .737 |
| One frame | .867 / .793 | .867 / .866 |
| Raw, 3 pieces | .375 / .352 | .375 / .355 |

Ratios are seven paired medians in the isolated cut kernel, not
ingest speed. Reserve alone barely helped the wide case. MA2101 tests
streaming the cuts and separately reserving the final piece roster
during actual cold and warm native CAS writes, including restart
verification before choosing any reusable patch.
