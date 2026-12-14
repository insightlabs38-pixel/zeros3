# MA3224: Detached identity-only multipart roster arena

The 4 MiB logical charge includes compact row offsets and copied
canonical key/ID bytes, not allocator rounding. Time stays as an
immutable value; no pointer to multipartUpload, its parts or a
larger key backing string is required. The admission clamp rejects
one byte below exact charge, accepts exact fits.

Two real release-name families with extra duplicate, Unicode and
long-key controls passed 240 exact compound cursor, limit and
canonical projected page checks per normal and race lane. Logical
rows+names cost 484,765 B curl and 199,029 B libarchive.

Cold capture was slower than retaining whole pointers:
curl 2.62 vs 1.46 ms and libarchive 0.74 vs 0.45 ms (three-run
medians). Warm detached 32-row projections took about 2.5–2.8 µs
and 2.5 KiB allocated. These measure methods, not signed latency.
MA3227 moves copying/sort outside the publication lock; MA3230
tests paying timestamp formatting once. Keep this unshipped
pending mixed behavior and cold admission costs.
