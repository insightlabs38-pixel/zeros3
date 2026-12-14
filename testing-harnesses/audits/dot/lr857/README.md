# LR857 · Program-cache isolation has a working-set boundary

[Atropos (SOSP 2025)](https://web.eecs.umich.edu/~ryanph/paper/atropos-sosp25.pdf)
distinguishes controlling admitted work from isolating resources for
work already admitted. [MOST (FAST 2026)](https://www.usenix.org/conference/fast26/presentation/tu)
shows why foreground/storage benefit depends on the capacity and
interference regime. Here, the analogous decision is whether a
background decoder may populate the same compiled-program cache,
not whether to change what it decodes.

On 20,000 synthetic accesses per lane, the 16 MiB disjoint-repeat
fixture cut foreground decodes from 1,327 to 90 under resident-only
probe, with no new background decodes. For overlap that fit, probe
increased foreground decodes 35→88 and background 60→170; fully
disabled background caching required 13,333 decodes. For a small
disjoint set that fit, removing background fills left foreground
decodes flat but gave up nearly all background reuse. A first-only
scan did not admit background programs at all.

Keep this a cache-work model. Do not choose a universal no-fill policy
from a forced-small-cache witness. MA3125 measures actual XD and
segmented-windowed readers; subsequent load tests need to include
the full-size overlapping working-set counterexample.
