# LR233: fine basis across a snapshot, collection and authority revert

After creating a snapshot on the original nginx release pair, replace the original CDC basis with an 8 KiB shared pin and publish the exact relative target. Repack and collect, restart and verify the live objects and snapshot outputs. Then delete and expire the basis key while the snapshot is held, expire the snapshot, and revert the remaining translated target to ordinary storage. Repeat with the main archive optimizer run immediately after publication.

| Stage | Fine pieces physically present | Basis authority | Pack allocated (both arms) |
|---|---:|---|---:|
| Published and collected | 157/157 | pin | 1,384,448 B |
| Basis key expired, snapshot held | 157/157 | pin | 1,384,448 B |
| Snapshot expired, target retained | 157/157 | none | 1,384,448 B |
| Target authority reverted and collected | 0/157 | none | 1,294,336 B |

All 21 original CDC basis pieces were absent. Running the archive optimizer in the second arm did not change the plan or the pack allocation; it added 307,200 B of non-pack allocated files in the test store. This test did not attribute that delta; verify with an isolated plan-cache control. The shared layout survives current maintenance and snapshot retention without adding a format. It does not remove the dependency: after the basis record itself retires, the translated target still needs its pinned pieces.

Reproduce on the MA443 overlay with LR222 inputs, LR232 compiler helper and the included test. `LR222_INPUT=… go test -count=1 -run '^TestLR233ReleasePinLifecycle$' -v`. Local operation only, not crash injection, replication or media-fault testing.
