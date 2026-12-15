# LR905: Sealing makes transaction units ineligible for redo, not absent

Untouched DF99/100 stock engine; 160 actual roots in each
ordinary lane. Authenticated journal-range copies and their
32-byte predecessors exactly matched visibility.log. Restore of
a disposable copy with the unsynced visibility suffix removed
reconstructed every journal byte and all current bodies. Normal
sealing then made every unit ineligible for active redo, while
the very same authenticated records still existed in the pack.

| Ordinary writer | Units | Duplicated frame bytes | Sealed unit payload + record/index framing | Allocated regular files before → after seal |
|---|---:|---:|---:|---:|
| Singleton | 160 | 16,800 | 45,760 B | 483,328 → 507,904 B |
| Eight writers, naturally grouped | 51 (up to 8 roots) | 16,800 | 26,031 B | 466,944 → 487,424 B |

Grouping reduced unit envelopes and per-unit framing; it did
not remove the duplicated visibility bytes. Allocated totals
also include other indexed data. This is a bounded native
storage witness, not a repack result, device write-amplification
estimate or power-loss experiment. Race matched the singleton
bytes and recovered all grouped roots; its scheduler formed 35
rather than 51 units, leaving 23,135 B of payload plus framing.
There was no active redo after either seal. No retirement rule change.

[Ordinary summary](raw/ordinary-summary.json) · [Normal](raw/focus.log) · [Race](raw/race.log)
