# DF96 ideas (beyond this batch)

1. **Remote-tier cache policy under offload.** Every DF96 measurement used local packs, where a chunk-cache miss costs
   a pread plus SHA-256 (~0.1 ms). On an offloaded store a foreground miss costs a remote round trip, and the remote
   page cache (64 MiB) and disk cache (1 GiB) hold the same pages by design. Whether background readers should also
   stay out of the remote memory LRU (not only the chunk cache) needs a shaped-RTT rig with offload running alongside
   optimize. That is a DF22/DF88 remote-lifecycle study, not a resident-cache change.
2. **Deep-verify purge of serving caches.** `purgeReadCaches` empties the chunk and manifest caches on every Verify. On
   holdout-p1 that cost ~300 manifest and ~240 chunk re-reads, a few ms in total, so the measured value of changing it
   is nil here. On a store with a large hot set behind a remote tier the re-warm would be round trips. Changing it alters
   the damage-visibility contract (section 14 comment), so it needs that contract re-argued first.
