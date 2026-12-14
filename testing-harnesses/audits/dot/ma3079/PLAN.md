# MA3079 · Bound LIST cache fills without serializing the store

MA3077 reproduced duplicate checked reads for same-page cold bursts after
unlocking LIST. Compare a bounded fixed stripe fence with a bounded per-key
flight table, keeping the verified page/cache API and default page shard
policy. A waiter may share only a successfully checked page; on a failed
leader read it must perform the ordinary read itself. A page larger than
the per-shard charge uses the original uncached route.

Separate actual signed identical LIST bursts from a real verified-page
primitive test with intentionally colliding distinct pages. Inject 2 ms
only in that holdout, record actual checked reads, time and errors, and
exercise one failing leader. No network/storage latency claims from
injected delays and no selection on the probe alone.
