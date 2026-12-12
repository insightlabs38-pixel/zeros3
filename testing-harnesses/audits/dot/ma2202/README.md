# MA2202: Reuse an absent persistent-cache file result within one fill

A/B cold and post-restart signed ranges, 56 exact responses, identical persisted cache file images. Alternative skips extra page-level disk probes only after a real ENOENT during one fill. It does not persist a negative entry or change cache-file content.

Cold median file-open attempts dropped from 74 to 6 (7/7 trials), with the same median 77 writes and 1,261,568 origin bytes. Wall ratio was 1.130 (3/7 better) and allocation 1.111 (2/7 better). Post-restart numbers were unchanged on actual opens, disk hits, and network I/O. Do not qualify this fast path: syscalls fell reliably but endpoint measurements did not improve.
