# MA29 active checkpoint: representation runtime and reader cache

Pinned DF33, 0905867a182544959692acbef8fc6bce9179aab8. Read-only DF34 checkpoint ada8bc7 freezes cold-tier holdouts and is not a new baseline. Measured output is pending.

- Root replacement and retirement leave obsolete FIFO records while accounted byte cost can stay flat, and an obsolete record can evict a later incarnation. The independent normal-lifecycle check passes the experimental generation plus bounded-compaction version. Compare stable FIFO, queue capacity, write churn and lock alternatives before selecting.
- Small full index scans allocate the 64 KiB maximum irrespective of actual verified row count. Count-bounded allocation and fixed previous-key scratch preserve the original SHA, read span and callback order, including callback mutation after a row is checked.
- Sorted catalog owner output tests measure known-size allocations and typed sort independently. One-byte recipe parser, embedded path storage, alternate read lock and exact root file/codec variants run as separate paths or ablations. Keep only demonstrated candidates and keep exact controls.
- Reproduce with the staged Go tests and shell runners against the frozen source; native test uses existing SQLite, CAR and Merkle generators, compaction and packed representation readers. Next record paired results, race, test identities, actual byte equality and scope limits.
