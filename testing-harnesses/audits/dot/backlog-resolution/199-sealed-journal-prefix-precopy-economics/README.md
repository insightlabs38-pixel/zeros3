# 199: sealed journal prefix precopy economics

**Held conditional, no native handoff change.** DF142 proposed extending preparation beyond packs to immutable sealed journal history. Existing owner DF143 source f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.

Actual local owned stores with 2048 and 8192 ordinary put/overwrite commits in 512 keys, two native seals per store. Reopened and verified all 512 current bodies and deep store integrity. Real sealed segment files only, approximately 0.21 and 0.94 MB (metadata-heavy, pack bytes zero in this fixture). Compare existing generic file transfer and full readback verification on a fresh stage versus a stage that has received the same verified bytes in advance. Four alternating pairs per size/filesystem, both paths preserve exact source/staged SHA and full final verification. This experiment does not activate a handoff, alter ownership, or trust name/mtime in place of checking bytes.

| Filesystem | Native commits | Fresh critical median ms | Prepared critical median ms |
|---|---:|---:|---:|
| tmpfs | 2048 | 0.751 | 1.012 |
| tmpfs | 8192 | 5.329 | 2.570 |
| ext4 | 2048 | 3.531 | 1.279 |
| ext4 | 8192 | 6.291 | 3.432 |

Precopy shifts writes and fsyncs ahead of the critical phase while adding an extra destination comparison read. Exact same logical source read and final verification bytes; additional preparation work is not free. The measurements are on a single local disk, small segments and metadata-heavy stores, not evidence of cross-host availability or a full handoff pause. Benefit on ext4 is real but only about 2–3ms at these sizes; tiny tmpfs loses. Larger, journal-heavy native deployments and normal serving-source lifecycle checks are prerequisite before modifying actual preparation. Existing full proof and ownership guarantees remain intact.

Reproduce with exact owner engine + retained test, ordinary TestBacklogSeal199CopyCost. Set ZEROS3_BACKLOG_SEAL199_ROOT to the desired scratch filesystem (owned disposable directories created within it). Both native runs pass. Initial compiler error from outdated test-only convenience methods preserved, corrected to actual current native ingest and read paths.
