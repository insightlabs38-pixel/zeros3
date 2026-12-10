# LR381 / MA841: locality signal is real, not a faster default
[Primary research and transfer](PLAN.md). In 116 real local native Git builds, page wrappers around the existing verified manifest reader preserved the called algorithm, logical inspection counts, representation identities and verified authoritative bytes. Two 64-KiB pages delivered the lowest backing-reader traffic on all four larger histories.

| Workload | Backing calls | Backing bytes delivered | CPU | Allocated bytes |
|---|---:|---:|---:|---:|
| Git OFS | .020 | .370 | .974 | .989 |
| Libarchive OFS | .014 | .291 | .980 | 1.093 |
| Git REF | .019 | .371 | .987 | .996 |
| Libarchive REF | .024 | .337 | 1.063 | 1.040 |

Ratios vs the existing cursor, paired within seven fresh processes per real fixture. One and two 16-KiB pages also reduced backing calls substantially; neither consistently reduced CPU. The counters represent calls and returned bytes at the **manifest ReaderAt boundary**, not disk sectors, syscalls or device I/O. The known small SHA-256 pack is an exact-output control only.
HOLD the page layer on local stores: backing call/byte gains did not justify the memory and REF CPU cost. Revisit only if a measured higher-latency backend or much larger independent corpus actually makes this boundary expensive, and still budget authenticated reads. [Receipts](raw/receipts.txt), [summary](raw/summary.txt).
