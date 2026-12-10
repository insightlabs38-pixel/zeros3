# MA777: Bounded snapshot read-size hint — qualified

Exact [MA766](../MA766/RESULT.md) add-on on closed DF63. Existing FileInfo from under the snapshot lock provides an allocation hint only for regular files with estimates from 16 KiB through 4 MiB. It is not used to accept contents or to shorten reads. Preserve stat ordering, EOF, other errors, short/growing files and the original limit+1 behavior. Ordinary legacy and portable bytes, file metadata and paged digest remain identical.

[Native screen](SCREEN.md): allocated bytes were 0.678× for 960-entry legacy snapshots and 0.673× for 2,880; stable in all nine rounds. The small legacy descriptor and paged-index read controls were neutral. Timing was variable; no CPU, service throughput, retained-heap or disk savings claim.

Seven focused race tests passed: ordinary file size drift, existing paged native wrapper parity, producer identity, restore-session decoding and deletion, portable compatibility, and the pinned FB11 index golden. Exact zero-fuzz reapplication reproduced source SHA-256 `7686eaedaa4cbde2b2a6979d698a53211620a334c3c4dfc3a665df07661b2605`. Fold into another review bundle only by regenerating its source fingerprint and qualifying the result. Not merged; no full-suite run.
