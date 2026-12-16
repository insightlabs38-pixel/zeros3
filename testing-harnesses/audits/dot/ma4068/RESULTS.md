# MA4068: most of the frame allocation reduction is lane sizing

Five rotated ordinary rounds; tensor and mixed-record plans, journal
non-mutation, 300 KiB and 2 MiB framed output/decoded data are exact under ordinary
and the race detector.

| Arm | Tensor allocated | Tensor elapsed (paired wins) | Mixed allocated | Mixed elapsed (paired wins) |
|---|---:|---:|---:|---:|
| Stock | 1,013,540,832 B | 1.560 s | 142,176,760 B | 0.361 s |
| Final envelope only | 993,165,920 B | 1.484 s (2/5) | 143,219,752 B | 0.390 s (1/5) |
| Residual and literal lanes only | 933,234,272 B | 1.454 s (3/5) | 142,411,336 B | 0.379 s (1/5) |
| Both sizing changes | 911,557,144 B | 1.279 s (3/5) | 141,302,936 B | 0.381 s (1/5) |
| Ordinary shift recoder only | 1,018,015,344 B | 1.529 s (3/5) | 143,992,392 B | 0.374 s (2/5) |

The tensor allocation result recurs across the two screens; ordinary
shift recoding is held. Combined sizing does not reliably speed the
mixed holdout, so retain it as a qualified candidate only after the
clean signed/native gates in MA4092. Keep envelope and lane attribution
separate; the final envelope provides only about one fifth of the
allocation reduction in this screen.
