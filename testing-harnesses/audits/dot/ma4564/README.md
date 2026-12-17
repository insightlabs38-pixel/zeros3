# MA4564: reuse sparse-file work buffers in managed backups

A real Go-distribution corpus, 384 files plus four sparse files and
an empty file, ran native capture, linked capture and staging restore.
Ordinary total temporary allocations (not RSS and not device writes):

| Operation | Stock | Patch |
| --- | ---: | ---: |
| Capture | 409.15 MB | 1.29 MB |
| Linked capture | 817.53 MB | 1.62 MB |
| Restore | 408.68 MB | 1.15 MB |

Every inventory byte, linked/inode relationship, independent restored
file digest and sparse allocation assertion matched in normal/race.
The two link proofs remain fully independent; only their scratch is
reused. Empty and entirely sparse files do not allocate a data buffer.
The buffer is operation-local (at most 1 MiB), used by the serial worker,
not by the parallel durability workers. No fsync or rename moved.
All six DF119 affected proof/backup/restore tests passed normally and
under race, including interrupted restore and sticky durability errors.
One producer stamp, exact inverse and both Linux builds passed.
No claimed production latency, physical write savings or format change.

The controlled 389-file fixture ran on the runner's temporary
filesystem; it checks sparse allocation there, not ext4 writeback.
