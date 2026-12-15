# MA3934: standalone exact metadata prefix patch

From pristine DF108/109, replace only the metadata-row prefix loop
with the engine's existing safe wordwise helper. No new dependency,
format change, boundary-key change, decoder change or altered I/O.
Original scalar byte/state reference (empty, shorter, duplicate,
binary keys and 8-byte boundaries), the real metadata checkpoint,
and portable snapshot compatibility passed ordinary/race; producer
check passed in ordinary. Both Linux architectures built; forward
and inverse apply byte-for-byte. This patch excludes all scratch
and archive-read experiments.

[MA3926](../ma3926/README.md) measured full tree build 5.95 → 4.63 ms
at 512-byte shared fields, 27.67 → 23.33 ms at 3,500 bytes, and no
meaningful change on the 377-file repository control. Allocation and
on-disk bytes stayed effectively unchanged; no deployed speed claim.
