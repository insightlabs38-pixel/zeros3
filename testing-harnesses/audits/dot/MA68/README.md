# MA68: Grouped authority-record I/O, heap and compaction

**Verdict: EFFECTIVE.** DF39 grouped authority records, lines 97,357–98,531. The useful changes preserve the existing format, record ordering, CRC, fsync/visibility and recovery contract.

| Workload | Stock | Candidate |
|---|---:|---:|
| 32 ordinary tail appends after a 752 KB active prefix | 24,122,816 B read | 3,616 B, same 32 reads |
| Sparse compaction, 1-in-17 survivor input | 888,864 B retained heap above fixture baseline | 58,448 B |
| Sparse compaction, 1-in-64 survivor input | 886,560 B retained heap | 20,512 B |
| Four hot keys, 3,000 versions logged | 2,996 historical group list entries | 44 distinct memberships |
| 256-frame append, heap allocation per op | 416,633 B | 210,870 B |
| Read seal for 4,096 frames, heap allocation per op | 1,228,736 B | 417,792 B |

- **Read just the newly appended tail.** Use the prior verified cursor while retaining absolute on-disk locations and the original incomplete-tail behavior. Full cold open and verification remain full-path. All record fingerprints and reopen bytes matched.
- **Stop churning fully live groups.** Seal overhead made 3,600 one-piece records look sparse although every frame was still live. Three stock cycles rewrote ten groups and copied 328,320 B per cycle without changing the 512,000 allocated bytes. The guard copied nothing. On 720 real bodies, stock copied 66,048 B each cycle without changing the 102,400 allocated group bytes; the guard again copied nothing. A separate retirement workload still dropped 3,179 tombstones. Unknown seals, gaps and groups with dead frames or tombstones retain the previous treatment.
- **Do less staging and indexing work.** For sparse compaction, retain only the winning spans instead of holding whole victim buffers through the durable append; copied/reclaimed bytes and verified records were unchanged. Check older memberships only for deciding tombstones, and drop repeated group IDs from in-memory history, where only membership matters.
- **Keep append and seal changes independent.** Single-frame append saves one allocation; larger batches allocate their concatenation once. Complete seal payload encoding and checked reads pre-size their buffers. The 4,096-entry payload wrote the same bytes with 685,466→155,648 B allocated. Local batch elapsed favored the new path, but single-frame timing varied.
- **Negative result: don't retain the parser slice by default.** Blind reuse cut active reload allocations 8–9% in this deck but grew the retained row array by 10–40% on four of six sizes and had mixed timing. The selected bundle leaves this out; it is not required for the other changes.

Ordinary B9 lifecycle/online/fault checks and all 33 process-kill cuts passed. The historical B8 binary refused grouped stores without modifying them. Native race, exact reopen and real-body deep verification passed. This is a branch-local patch set, not an assertion of a full root suite or a deployed change.

[Method](METHOD.md) · [Reproduction](REPRODUCE.md) · [Tail patch](patches/tail.patch) · [Density guard](patches/density.patch) · [Next](NEXT.md)
