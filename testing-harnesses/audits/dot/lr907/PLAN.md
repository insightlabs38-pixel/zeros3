# LR907: Separate first real storage from a warm dedup path

Repeat LR904’s independent publisher-hashed raw and gzip image
controls into a fresh ZeroS3 store for every timed request.
The first chunk must be absent before PUT. Compare the same
four arms, exact signed readback, ETag, native chunks, Linux
allocated regular-file bytes, and deep verification. Content
is loaded and signing prepared outside the measurement.
This is cold ZeroS3 state, not cold host page cache.

If raw images gain and the compressed controls do not reliably
maintain parity, retain the explicit experimental status.
Do not change default boundaries, selectors or pack layout.
