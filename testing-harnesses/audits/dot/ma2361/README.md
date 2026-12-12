# MA2361: a negative offload hint survives ordinary retention

Create a sealed inline-manifest pack. A second independently stored manifest shares its data chunks. Place only the first pack cold, run the online planner once, and show that it keeps the cold pack local while the first manifest is live. Delete and prune the first object. A complete scan shows the original cold pack still holds live shared data but no live manifest.

The cached gate remains false after retention. A fresh exact plan finds one eligible pack. Applying it verified every remote object byte; the survivor was restored byte-for-byte and by SHA-256. On the fixture filesystem the pack allocated 53,248 local bytes before and the sparse stub 8,192 after; this is a single local allocation observation, not a storage savings rate. The trigger is ordinary version retirement, with no access-control or integrity change.

MA2364 tests releasing stale hints using already-computed pack usage; the real offload scan and guards remain authoritative. Reproduce with `bash ma2361/run.sh`.
