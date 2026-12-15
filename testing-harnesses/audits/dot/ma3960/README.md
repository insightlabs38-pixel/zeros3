# MA3960: eliminate dense empty hashes in small namespace projections

Project the same relative namespace keys, full root, and exact
4-byte/32-byte branch responses. On creation, the ≤128-row arm
keeps only populated hashes and promotes once a commit would
exceed 128 populated leaves. Dry verification does not promote.
Larger initial scopes use the existing dense representation.

| Rows | Stock allocated | Bounded sparse | Native constructor median |
|---|---:|---:|---:|
| 0 | 2,237,232 B | 272 B | 947 → 0.6 µs |
| 1 | 2,237,984 B | 3,024 B | 765 → 5.5 µs |
| 32 | 2,256,504 B | 38,440 B | 778 → 98 µs |
| 128 | 2,315,448 B | 135,432 B | 1,076 → 273 µs |
| 129 | 2,315,912 B | 2,315,912 B | 870 → 969 µs |
| 4,096 | 4,780,856 B | 4,780,856 B | 4,257 → 4,275 µs |

Seven paired rotations per constructor control. These are cold
tree allocations measured inside one process, not retained heap or
whole signed sync latency. All six geometry/lookup/commit controls,
randomized projection, and actual signed projection replication
matched normal and race. Clean MA3970 stages exact independent
dense parity and cross-builds. Hint-digest work is separate, with
no change to proof, MAC, scope, token, or wire data.
