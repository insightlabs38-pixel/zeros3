# MA177: reuse verification work on the signed paged catalog
**Selected audit patch; no on-disk format changes.** The signed paged list used to reconstruct every full portable descriptor, hold all entries, and discard them after returning summaries. The [LR114](../LR114/README.md) leaf-fragment experiment gave us a narrower choice than caching complete roots. Only the signed catalog projects summaries now; flat signed lists still use MA176, and show, restore, GC, and bundle readers still use the previous full decoder.

For each visit the engine opens and rereads the current page, freshly hashes its bytes, and checks the same tree geometry, row order, counts, and row validity. Only that digest match authorizes taking owned parsed rows and canonical JSON fragments from a cache shared **within the request**. The portable frame identity is recomputed from the current descriptor head, leaf JSON in order, and CRC. The two memo tables each cap at 64 entries and 2 MiB estimated retained charges; the descriptor scratch is independently capped. Those caps do not imply a cap on the entire request: current descriptor proof work still scales with its rows.

| Native shape | P2 ms before → after | P2 allocated MB | P4 ms before → after | P4 allocated MB |
|---|---:|---:|---:|---:|
| Same root | 78.00 → 15.35 | 53.13 → 1.53 | 71.68 → 16.73 | 59.07 → 1.57 |
| Alternating roots | 72.17 → 15.72 | 55.01 → 1.54 | 72.07 → 15.56 | 59.33 → 1.66 |
| Drifting root | 71.08 → 18.95 | 53.67 → 2.87 | 79.06 → 17.93 | 61.00 → 2.01 |
| Full rotation | 13.80 → 12.54 | 9.03 → 6.08 | 12.15 → 12.17 | 9.43 → 6.19 |

Pinned 2/4 Go Ps with normal GC, ten samples per mode and shape, alternating ordering. These are service-side catalog projection calls on local working sets, not end-to-end HTTP throughput or RSS. Separate native signed tests check exact List and Show results; the work does not reduce page opens, physical reads, or bytes on disk. Full rotation is the protected low-reuse control.

Qualification: 29 focused native cases, 11 race cases, standalone build and vet, and an exact patch reapply. Local integrity fixtures include empty trees with both empty-entry representations, escaped row fields, and freshly damaged or missing pages after the request-local cache is populated.
