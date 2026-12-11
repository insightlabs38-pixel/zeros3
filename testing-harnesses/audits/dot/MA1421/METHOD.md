# MA1421: test whether immutable-pack estimates outlive their liveness input

DF72 samples only records live in the current mark but remembers the result by pack identity and block size. A physical pack can stay immutable while visible history changes. This experiment writes and verifies real deterministic raw packs (two widths and five incompressible/text blends), then feeds the exact stock screen fresh marks over the same stored pack. Compare old memoized, subsequent hot-cache, and forced-cold estimates and threshold decisions.

Controls include a genuine live-count reduction and a swap that has identical live record count, logical bytes and stored bytes but different live identities. The stock path must actually take zero sampled bytes on the hit and nonzero on recalculation. This is a local selection/efficiency audit, not an integrity defect or user-visible reproducer. No engine change; do not infer end-to-end reclaim until a real history-retention scenario shows it.
