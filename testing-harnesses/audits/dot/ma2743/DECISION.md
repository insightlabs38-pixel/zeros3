# Seal only the physically qualified prefix hint

MA2740 qualifies the original MA2738 hint, not the outside-lock
experiment. Publish a single exact-owner patch with regenerated
source map and producer stamp only. Require exact generated-only
differences against the measured engine, unchanged producer
closure hashes, zero-fuzz reapplication, native new/duplicate
publication, segment and reader transition coverage under race,
a signed handler control and Linux amd64/arm64 builds.
No other performance or format patches in this artifact.

Fuzz the exact sealed membership helpers in a minimal standard-library
module to cover arbitrary short/long names, tiers, duplicate rows, and
tombstones without recompiling the entire engine with coverage. This is
algorithm-level fuzzing, not a filesystem or live S3 fuzz run.
