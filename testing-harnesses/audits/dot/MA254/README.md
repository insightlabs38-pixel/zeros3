# MA254 complete: prove a catalog generation follows visibility

**Preview only, no ordinary engine change.** Add one process-local generation protected by the existing snapshot catalog mutex. The common descriptor publish path (also used by bundle import) advances it after successful rename, before directory sync or return. Deletion advances after successful unlink. An unsuccessful attempt with no visible change leaves it unchanged. No wire, catalog format or durable-generation behavior was introduced.

Native checks cover a transient snapshot publish/drop that leaves the original before/after endpoint unchanged, visible file after a controlled post-rename sync error, absent file after a controlled post-unlink sync error, and an already-absent removal control. The controlled sync callback is a fault seam, not a power-loss or device-failure claim. Valid ext4 data and all original integrity/durability gates remain in place; CPU potential is not claimed.

Native test and 15 focused race tests passed. No runtime reader yet consumes the sequence. To use it safely, the reader still needs the process-lifetime and file-byte ownership rules demonstrated in MA253, plus a bounded availability policy under churn. The preview deliberately avoids nested lock acquisition and never claims snapshot-wide atomicity on its own.
