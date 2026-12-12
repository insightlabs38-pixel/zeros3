# MA2121: size each seal-verification worker's own scratch

Keep the same native file/hash/index verification. Instead of sizing
every worker to the global maximum segment size, allocate on that
worker's first segment and grow in power-of-two classes, up to the
old 1 MiB maximum. Compare both sizing policies with stock on
authentic short, mixed, and two-large-segment panels. Every
descriptor and parsed index matches; sampled object bytes survive
deep verify and reopen.

| Panel | Stock per verify | Global maximum | Per-worker |
|---|---:|---:|---:|
| Eight short segments | 2,112,910 B | 19,478 B | 19,337 B |
| One wide, two short | 2,104,931 B | 2,104,968 B | 1,058,355 B |
| Two wide, one short | 2,105,602 B | 2,105,586 B | 2,105,595 B |

Seven rotated trials, 32 direct verifier calls per mode. Per-worker
sizing handles the asymmetric panel without increasing allocation
in the balanced panel. MA2122 checks the actual shared-open path.
Ascending sizes can cause reallocation; MA2124 probes that case
before a clean change is selected.
