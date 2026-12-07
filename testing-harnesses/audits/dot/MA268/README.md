# MA268 complete: skip copying an already-stale chunk cache offer

**EFFECTIVE in the invalidated-offer cohort.** The native chunk cache already rejects old-epoch admissions under the write lock after a purge. Previously a stale repeat offer that would otherwise be copied still cloned the entire verified chunk before that check. An early epoch load now skips the dead work immediately before cloning. The existing in-lock check still rejects a purge racing the copy. First sighting, throttle, already-present and ownership behavior stay unchanged.

In nine rotating rounds on native cache offers with a freshly warmed repeat door, 96 old-epoch 64 KiB offers cloned 6 MiB before rejection; 256 KiB offers cloned 24 MiB. The exact candidate cloned none in those cells, and stale counters and zero resident entries matched. Fresh repeats still admit the same cache-owned bytes with comparable heap; tiny fresh-wall timings vary, so this is not a universal read or cache-hit speedup.

Normal and race probes include the cache's existing boundedness, scan resistance, admission adaptation, diagnostic integrity, and inherited XD flight-generation checks. DF45 producer identity, standalone build and vet passed. No admission policy, digest, on-disk storage, stale TTL, or network changes.
