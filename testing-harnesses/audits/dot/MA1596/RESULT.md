# MA1596: bounded stream-task reuse on DF73/74

Base `6a060cad098a2347326645d02fff33bf072a0d93`;
engine blob `e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5`.
[Apply this patch](stream-task-reuse-df7374.patch) to that base.
Only recycle one stream's task and its planning slices after its
ordered consumer and pack-run reader release them. A fresh done
channel is still used. No cross-stream retained pool, body reuse,
weaker verification, worker-count/queue change, or new format.

[MA1594](../MA1594/RESULT.md) reduced counted allocations 12.2%
at the stock run cap on fragmented objects. 560 recycled tasks
avoided about 1,660 allocations per four requests, close to the
task plus two planning slices per reuse. The contiguous layout
in [MA1592](../MA1592/RESULT.md) showed little gain.

Qualification: four normal/three race tests, eight exact signed
streams in each mode plus the existing early close/idempotent
EOF, pipeline admission and serial-fallback controls. Both Linux
builds, zero-fuzz application and verified producer source seal
with unchanged producer checksums. Separate from the cold
lifecycle and journal patches; combine logic and regenerate
one source seal if taking other audit patches.
