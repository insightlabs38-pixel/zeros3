# MA2650: signed HTTP compression control for actual descriptors

Without changing the engine, a lab peer optionally gzip-
encodes already-admitted native describe responses only
when the negotiated HTTP header allows it. Compare
duplicate plain controls and gzip on exact signed replies
for different real curl/CMake releases, CMake aliases,
and wide 65 MiB aliases. Check decoded descriptors and
explicit non-negotiating compatibility.

Reported byte counts are actual test response bodies.
This alternative keeps the engine's existing uncompressed
response admission limit and does not prevent native
splitting. It does not implement or require HTTP
compression on the production path.

All 45 focused and 45 race trials were exact; the
unnegotiated client retained plain replies. Actual wire
bytes fell from 50,467→21,412 on the distinct release set,
140,963→24,025 on CMake aliases, and 730,755→16,173 on
a deliberately repetitive wide-alias fixture. This last
row is not a forecast for uniformly large real manifests.
Compression used more total Go allocation and was slower
on the smaller signed fixtures; no default is selected.
