# MA691: the warm penalty was missing path presence, not packed transport

Same DF55 engine, same compact serialized index, same native CRC/decode and two fresh receipts per arm, eight verified graphs each. Both the pack and loose seeding are common setup. The zero-byte stub arm provides only existing inodes at the exact former loose-entry paths. It reads all payloads from the packed bundle and writes no entries. It is a causal control, not a candidate format.

| Family | Native A (ms/8) | Packed duplicates | Packed only, no stubs | Packed and empty stubs |
|---|---:|---:|---:|---:|
| TypeBox | 497–627 | 444–489 | 2,141–2,218 | 417–419 |
| Vue core | 284–474 | 272–377 | 1,253–1,295 | 271–301 |

TypeBox alloc 572 / 562 / 976–977 / 562 MB; Vue 240 / 232 / 456–459 / 232 MB in the same order. Every arm has an identical cache-disabled graph signature, 697/124 options served per graph and no cache writes. Feature and shortlist counters and other native counters also match. The unlinked arm alone read 1,216/248 additional E estimate frames per eight graphs (no meaningful changes to D/F/P reads). One cannot rely on the current native PlanReuse counters to reveal this otherwise unused eager/preverification work.

Source: DF55 lines 103486 (`warmVerify` shortlist existence shortcut) and 103793 (`pairCached` used to avoid building unnecessary prediction trials) directly use `os.Stat`, bypassing the packed get. Those probes can report absent even when native `get` later finds the entry in the bundle. Leaving files or stubs preserves both probes. MA692 routes both through the exact packed index and isolates the recency hook; neither fix is promoted without qualification.
