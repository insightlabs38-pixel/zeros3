# MA3598: clean combined prefix and raw assembly scratch
One producer stamp composes MA3580 and MA3584. The prefix
worker reuses buffers after synchronous hashing of verified
records; the large assembly path only reuses raw packed
buffers, owned by the exact in-flight slot. No change to
read/fallback semantics, hashes, clocks, output or layout.
Use separately or use this combined patch, not both.

Seven ordinary and six runtime race groups, current
producer, exact forward/inverse and Linux amd64/arm64.
True release curl/CMake signed complete/ETag/GET are exact
with settled prefix and in the disabled-prefix control.
Existing DF78 canonical assembly, prefix races, paged
reopen and signed concurrent replacement are intact.
MA3586 prices the real interaction: allocation savings
are route-specific, not additive; no generic latency win.
