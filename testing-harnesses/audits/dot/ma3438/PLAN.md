# MA3438: bounded old-tail quarantine during actual owner repair
[DJFS, FAST 2025](https://www.usenix.org/system/files/fast25-yoo.pdf)
describes directory-centered application persistence. [JFS, OSDI
2025](https://www.usenix.org/system/files/osdi25-pan.pdf) illustrates
storage-dependent crash-consistency boundaries. In ZeroS3, the file
and parent-directory operations above the quarantine are distinct;
do not infer power-loss durability from a process-only crash test.

Price only buffering the old journal tail before repair. Preserve the
current cap, EOF-prefix behavior, immutable temp/sync/rename path, final
parent sync and later journal-write order; do not change chain writes.
Use exact original journal bytes and quarantine digest after real
owner reopen, small/large synthetic tail extensions at the same durable
cut, and an early streaming read failure with no final or leftover temp
file. Process-crash and power-loss claims are separate. A failed trial
copy may leave the empty quarantine directory; no repaired journal
should be written in that case. Remains experimental until qualified.
