# MA960: qualify ZIP parsed-cache accounting, not a new eviction policy

Pristine DF64 optional correction. Charge the shared table backing once, plus the actual per-entry unit slice capacities and conservative roster/header sizes. No on-disk or protocol changes.

On an independent native Git release archive, 600 signed raw directory ranges and two whole replays passed under race after reopening. At 2 MiB it retained 1,982,048 observed bytes with 1,982,648 charged, and 15 roots; at 4 MiB and default it retained all 20 roots with 2,742,528 observed and 2,743,328 charged. Values are backing-capacity estimates, not total process RSS. Peer timing was noisy; do not claim a speedup.

The cache lane passed before its enclosing 240 s timeout interrupted the separate producer test. The remaining producer and DF64 descriptor proofs passed in a fresh race invocation without repeating the cache lane. Producer regeneration, zero-fuzz reapplication and isolated Linux amd64/arm64 builds are recorded. Patch SHA-256: 30a20da6e91039fbbf1efea7c845b75839f052983d2eae69cbc8876912eda881. No full suite or direct production integration.
