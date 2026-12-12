# MA1899: Qualified dual-presized tombstone read, not the preferred large-read path

Current DF79 alternative to MA55. Both bounded input and authenticated
ID list are pre-sized; original file, digest, and order checks remain.
Five focused tests, four race checks, exact patch, and both Linux builds
pass, including refresh, snapshot reactivation and compaction. Keep as
a reference; [MA1900](../MA1900/) compares the stronger older streaming
reader on this same engine and avoids an additional full raw buffer.
