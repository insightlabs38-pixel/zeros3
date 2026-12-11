# MA1231: measure buffer size and charge independently

**Outcome: qualify the two knobs separately; no default change.** Pinned DF69/70 sequential remote pack reads use 4 MiB buffers and a 64 MiB charge cap. We tested stock, sized slabs with the same charge, and sized slabs with matching charges. Each pack reader paused after its first read so active windows coexisted. Data was then read to EOF and compared with the pre-offload SHA-256. Four interleaved triples per physical cohort, 720 full pack scans in total. None leaked a window, and the fixture guard verified actual cold pack bodies.

| Physical cohort | Peak live payload buffers, stock / sized / sized+charge | Median origin GETs | Exact origin bytes, each arm |
|---|---:|---:|---:|
| 32 short, 267,256–484,114 B | 64 / 8 / 16 MiB | 57 / 60 / 32 | 9,891,064 |
| 24 medium, 1,127,432–1,127,976 B | 64 / 32 / 48 MiB | 32.5 / 34 / 24 | 27,040,416 |
| 4 wide, 6,297,452–6,298,064 B | 32 / 32 / 32 MiB | 8 / 8 / 8 | 25,171,712 |

The unchanged-charge arm isolates payload memory from I/O admission. It matched the stock peak charge and shrank live memory, but did not reliably reduce GETs. Matched charging admitted all short and medium readers and never exceeded the measured charge cap; it spent more memory than sized-only to eliminate budget retries. Wide readers can each hold two windows, and the wide control did not change. Short sized+charge improved all four paired CPU and wall observations, but the medium result was mixed; these are not production throughput figures.

The first pilot used tiny objects whose packs stayed local. The second run's short fixture had no actual body below the 512 KiB guard, but its medium and wide subtests passed. The final run selected packs explicitly for raw repack and executed only the missing short subtest. Both earlier receipts remain attached. The successful experiment counted live slab capacity, not idle pool retention or process RSS. For a deployable patch, start with matching format and verification, independently qualify sized-only, then test matched charge on mixed short/long packs with a slow origin and latency-sensitive peers.
