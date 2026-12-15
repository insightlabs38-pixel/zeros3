# MA3438: bounded old-tail quarantine during actual owner repair
Primary readings: [DJFS, FAST 2025](https://www.usenix.org/system/files/fast25-yoo.pdf)
on directory-centered application persistence. The ZeroS3 quarantine spans two directory
levels, and [JFS, OSDI 2025](https://www.usenix.org/system/files/osdi25-pan.pdf)
on storage-dependent crash-consistency boundaries. Neither makes
regular ext4 file-data sync equivalent to directory publication.

Price only buffering the old journal tail before repair. Preserve the
current cap, EOF-prefix behavior, immutable temp/sync/rename path, final
parent sync and later journal-write order; do not change chain writes.
Use exact original journal bytes and quarantine digest after real
owner reopen, small/large synthetic tail extensions at the same durable
cut, and an early streaming read failure with no final or leftover temp
file. Process-crash and power-loss claims are separate. A failed trial
copy may leave the empty quarantine directory; no repaired journal
should be written in that case. Remains experimental until qualified.
