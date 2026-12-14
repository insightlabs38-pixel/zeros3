# MA2979 · Qualified exact canonical path classification

Standalone patch against the pinned integrated DF92/93 owner.
For a decoded lowercase digest inside the normal two-level
shard walk, compare its two path components directly. Construct
paths for odd files, nested directories and all nondefault-root
fallbacks. No fresh lstat, age criterion, validation or retirement
behavior changes. The compact inventory experiments are excluded.

Eight focused test groups passed normally and under race,
including exact canonical/misplaced/nested/top-level/uppercase
classes, alternative-root fallback, the integrated oracle,
physical reclaim, restart and concurrent publication. Exact
patch reapply, unchanged producer closures, and Linux
amd64/arm64 builds passed.

Artifact: `sealed-df9293-canonical-loose-paths.patch`.
Benchmark evidence is separate: [20k native discovery](../ma2978/README.md)
was 18–19% less scheduled discovery CPU. Do not infer whole-run
maintenance or service speed from that experiment.
