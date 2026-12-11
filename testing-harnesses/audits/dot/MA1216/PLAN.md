# MA1216: qualify independent failed disk-probe scratch reuse

A single synchronous fill owns one reusable read frame for failed
disk probes. A successful verified page takes ownership and clears
the borrowed pointer before another probe can write. File open,
pread, trailer/CRC, miss accounting and invalidation remain exact;
no negative lookup or remote-cache policy change. Test sparse seeded
and dense restart, absent disk cache, retained success ownership,
DF22/23 normal/race and both Linux builds. Keep separate from MA1208.
