# MA2970 · A vanished entry really truncates the current stats walk

On the exact integrated DF92/93 owner, a real ext4 file was
removed after directory enumeration but before its entry metadata
read. The current scan reported success while counting only the
earlier file. The candidate skips the disappeared entry and
continues to the later file.

| Scan | Current totals | Corrected totals | Unreachable remains |
|---|---:|---:|---:|
| Loose chunks | 1 file / 2 bytes | 2 files / 7 bytes | 1 / 2 |
| Manifests | 1 / 2 | 2 / 7 | 1 / 2 |
| Generic size | 1 / 2 | 2 / 7 | 0 / 0 |

Stable three-file and missing-root controls passed. This fixes
a partial-success accounting result, not atomic snapshot
semantics or a change to GC decisions. The reproducer uses a
test-only hook; [MA2971](../ma2971/PLAN.md) validates a hook-free
standalone diff on the new owner.
