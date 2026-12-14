# MA2923 · Qualified DF91 grouped bundle with reopen and suffix refresh

Preferred combined authority artifact for original closed DF91.
It includes MA2909's qualified grouping portfolio, bounded
multi-file seal scratch, and suffix-only active refresh. Uses
one frame scanner with explicit origin and optional typed scratch.
No disk format, tomb, durability, locator, or new threshold policy.

Both real ext4 reopen trees and the interrupted-tail/shrink/
rollover fixture reproduced exactly: 610 signed reads each in
normal and race runs. Eleven focused groups passed in each,
including cross-process, online/concurrent and producer identity.
Linux amd64 and arm64 builds and exact patch reapplication passed.

Use `sealed-df91-group-bundle-with-reopen-and-tail.patch` against
original DF91, or the incremental patch against exact MA2921 only.
The earlier standalone CPU/bytes metrics belong to their workloads,
not a combined CPU claim. Replay with `bash ma2923/run.sh`.
