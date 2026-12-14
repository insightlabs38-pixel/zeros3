# LR868 · Anchor-relative snapshot keys, exact lookup before native adoption

Test the two-level string dictionary idea only at the scope of restore
session keys. Use restart blocks of 8/32 sorted rows; each suffix is
relative to its block's first key rather than to its predecessor, giving
direct access without parsing earlier keys. Compare a flat byte arena
plus 32-bit offsets as the cheap control. Include original curl,
libarchive and CMake file trees from verified release tarballs and a
same-count low-prefix control; don't merely monetize synthetic repeated
prefixes. Validate every member, less/greater/mid-block absent probe and
opaque byte ordering. Count actual encoded bytes and offsets; do not
present Python time or accounting as Go lookup/memory. No persistent
format, hashing, admission changes or dependencies. Hold in the engine
until a native signed test shows the extra comparisons pay their way.
