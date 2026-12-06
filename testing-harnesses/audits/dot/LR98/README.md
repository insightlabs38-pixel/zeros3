# LR98: scratch size trades against read cost, not checksum work

On two independent 96 MiB warm files, small scratch sharply lowered
cumulative allocation without changing one block proof. With four
Go processors and two concurrent scans, 64 KiB active-worker
windows used about 0.53 MB vs 8.39 MB and 0.86× paired elapsed.
They also increased ReaderAt calls from 192 to 3,072. On one file,
forcing a single hash worker slowed the same proof; keep the
parallelism for larger prefixes. Disabling SHA-NI changed absolute
time but not any accepted digest or the worker-count conclusion.

In the separate 64 MiB shape with 1 ms injected per ReadAt:
1 MiB performed 64 reads in 38.5 ms median; 256 KiB made 256 reads
in 100.6 ms; 64 KiB made 1,024 reads in 301.9 ms. This is not a
disk-latency estimate. It shows why a smaller cap needs evidence of
cheap individual reads, not just a memory saving in a warm benchmark.

Ordinary block order and SHA-256 proof were exact in every measured
arm; the shaped-reader test passed under race. No engine or
persisted-block changes, no new default scratch cap. Preserve MA160
as the preferred source and keep sizing controls reproducible.
