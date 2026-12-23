# 189: Native volume map-cache shared hit lock trial

Independent DF143 engine. Current-generation map cache hits return immutable verified data without modifying ownership, charge or generation. Prototype RWMutex shared lock on current hits, release and recheck under existing exclusive lock on misses/old promotion. All existing charge and two-generation rotation rules remain, no changes to verification or stored representation.

Actual native fully folded sparse map, 4096 extents, real CLDR data and zero/hole cases, repeated read-only shared VolumeReader on native 4KiB ranges. 32768 checked random reads per lane, 1/2/4/8 concurrent requests, warmed verified paths; two rotations in each interleaved binary run. All 64 native timed lanes and 16 stock setup lanes exact, native deep verification, candidate producer identity and independent replay pass.

Median wall, ms:

| Mode | Readers | Mutex stock | RWMutex trial |
|---|---:|---:|---:|
|Hole|1|20.29|22.51|
|Hole|2|15.36|17.34|
|Hole|4|15.23|68.60|
|Hole|8|14.50|15.47|
|Mixed|1|21.71|32.46|
|Mixed|2|19.19|17.19|
|Mixed|4|20.54|15.17|
|Mixed|8|15.96|13.40|

Concurrent mixed shape improves at 2–8 readers but current hotspot is not a universal contention bottleneck, and hole/single-reader regressions make shared locking unsuitable as a broad default on this two-CPU panel (large timing outliers). Held. Consider targeted immutable top-node reuse under a bounded per-reader lifetime rather than a global cache lock change. No cumulative; ordinary native proof only.
