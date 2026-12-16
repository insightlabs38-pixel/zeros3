# LR1026: one byte-only verdict does not survive call pricing

Take the actual MA4234 packed-source demand and calls for archived
version one. Define the sensitivity score as stored bytes plus
packed calls × an assumed price measured in equivalent bytes/call.
This aligns the comparison, not the backing service: no network,
media, concurrency or wall-clock coefficient is estimated here.

With verified reuse off, the no-ZN7 replacement reduces both source
bytes and calls across all eight family/width rows. With reuse on,
the three non-whole Pythia rows reverse on both axes, so no
nonnegative call price can rescue that replacement there. OLMo
128/512 KiB larger byte demand trades for fewer calls: the crossover
is about 132.7/57.1 KB per call, respectively. Pythia whole crosses
near 9.25 KB/call in the same direction. These crossover prices match both the ordinary
and race lanes. A
single scalar cannot establish domination across both workloads.

The [November 2026 cloud OLAP study](https://arxiv.org/html/2611.33977v1#S4)
uses a related separation for remote downloads; its coefficients and
hit metrics do not apply to these local engine counters. The
[size-aware policy study](https://arxiv.org/html/2610.21035v1#S3)
explicitly distinguishes byte and object objectives, and the
[cache throughput paper](https://link.springer.com/article/10.1007/s11134-026-09986-1)
provides the contention counterexample. None measured ZeroS3.
Physical ext4 and retaining cache memory are separate costs; no
planner/default or throughput recommendation follows from this model.
