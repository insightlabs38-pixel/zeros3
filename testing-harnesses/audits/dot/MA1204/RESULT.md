# MA1204: reuse miss probe scratch without sharing successful pages

On two real archives, seed sparse interior ranges, restart, then replay
cold whole reads and short warm ranges. All 648 signed seed/measurement
responses and disk-hit ownership checks passed. At 32 MiB, each cold arm
had 438 misses, 22 hits, 438 writes, 5 GETs and exactly 7,166,203 wire
bytes. Reuse retained zero warm wire bytes and the disabled-disk control
had unchanged output and traffic.

Cold cumulative allocated-byte paired median was 0.867× (5/6 better,
one 1.086×); allocation count was 0.931× and lower in every pair. Warm
allocation was flat. CPU and wall varied, so no speed claim. The
scratch is behind a trial mode; a successful hit takes exclusive
ownership, and subsequent files, holes and the short final slot cannot
overwrite it. Isolate misses before proposing a clean patch or stacking
with the independent write-frame change.
