# MA266 complete: separate manifest in-flight loads across a cache purge

**EFFECTIVE, selected exact overlay.** Manifest cache purge already advances the generation and rejects insertion from earlier loads. But a caller starting after that purge could still join an old in-progress load, receiving its result instead of starting the fresh backend read the purge promises. Replacing that flight also exposes the opposite race: an older completion can delete the newer flight if cleanup is keyed by digest alone.

The candidate tags each flight with its existing shard generation. A post-purge call only joins the current generation. Cleanup removes only the identical flight object, not a newer same-digest flight. Old callers still get their original result. Cache population, error translation, TTL, normal same-generation dedup, SHA and binary validations remain unchanged. No journal, server wire or persistent format change.

A deterministic internal test controls load release via channels; four combinations cross which completion happens first and whether fresh storage reports success or failure. Stock does not start a second backend load while the first is pinned. The candidate starts exactly two, counts one rejected stale insertion, preserves a replacement under old completion, propagates a fresh failure, and never caches the old result. This is a defensive cache-contract test with stubbed backend callbacks, not a claim about attackability or corruption rates.

Five focused native probes and 24 repeated race probes passed, plus standalone build/vet and unchanged DF45 producer identity. Cache purge of multiple shards remains the existing per-shard operation; no global read epoch or change to periodic revalidation is claimed.
