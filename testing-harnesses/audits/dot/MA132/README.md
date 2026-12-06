# MA132 complete: reuse disk-cache write scratch
Select two independent wins together: private scratch for each slot write and construction of the exact existing cache name without generic formatting. The patch retains one WriteAt per slot, the bytes copied and covered by the existing CRC, reopen semantics, disk space checks and the same object-identity namespace. The pooled buffer may stay resident between writes; these are allocated bytes per operation, not process memory claims.

| Warm local fixture | Stock B/op | Selected B/op | Paired time ratio |
|---|---:|---:|---:|
| Full persistent-cache put | 18,488 | 56 | 0.638 |
| Short key and root naming | 376 | 96 | 0.553 |
| Long root naming | 2,792 | 1,840 | 0.679 |
| Persistent-cache get | 18,440 | 18,440 | 1.000 |

The split-read alternative reduced 2,048 allocated bytes per hit but took 1.20× time; keep it as evidence, not a default. It makes two separate application ReadAt calls; the cloud sandbox did not allow syscall tracing, so we do not claim observed syscall counts. Name-only tests validated 8,192 identities including long and non-ASCII names, and slot checks verified complete and partial pages through reopen.

In three paired native replay runs both sources wrote 831 slots during a cold pass, then returned 831 persistent hits with no remote GETs after restart; exact wire counts and useful byte totals matched. Cold wall medians were 144 versus 153 ms and restart medians 58 versus 46 ms, so no system-level timing gain is established. Race checks ran 12 iterations of 8 writers and 128 disjoint pages, including reopen checks. Focused restart, corruption recovery, torn-slot, eviction and handle-bound tests passed. Standalone build and vet passed. No real WAN or full root suite was tested.
