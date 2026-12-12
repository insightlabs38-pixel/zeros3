# MA1881: Deferring XOR on healthy stripes did not earn a patch

On top of MA1880, six rotated pairs at 9 and 33 MiB. Deferring XOR until
a stripe actually needs reconstruction preserves the checksum checks,
full restored bytes and sidecar bytes in all 24 healthy cases.
Median recovery CPU was 28.49→27.97 ms and 106.97→106.30 ms, with
essentially unchanged allocation (about 10.77 MB). Checksums, reads,
full-file write and post-write verification dominate. Do not add a
separate loop based on these results. This performance probe tests
healthy replay; existing repair checks were qualified in MA1880.
