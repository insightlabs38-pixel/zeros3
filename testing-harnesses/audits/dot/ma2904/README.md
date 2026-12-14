# MA2904 · Pin decoder advantage shrinks on real signed ranges

21,504 timed 4 KiB signed responses were exact on fresh ext4.
Each timed pinned arm forced 512 authority decodes per batch; the
no-authority control forced zero. Three distinct 3 MiB wide-object
fixtures produced 48, 49 and 55 native CDC pieces rather than a
synthetic decoder-only width.

One-piece lane: 1.7% fewer allocations by count, essentially flat
total allocation bytes, 3.5% less paired CPU (5/7). Wide lane:
9.0% fewer allocations by count and 2.7% fewer bytes (7/7), CPU
2.6% lower (4/7). Wall changes were 1–2%, not a robust serving gain.
The larger MA2898 parser-only ratios do not survive end to end.
Hold the combined decoder change; retain the implementation and
evidence for workloads where profile data actually show many pins.

Reproduce with `bash ma2904/run.sh`. The harness is in-process
and does not model HTTP transport or cold physical media.
