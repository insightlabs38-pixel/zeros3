# MA410: price a canonical chunk only after checking whether it exists

**Selected in the closed-DF48 audit overlay.**
The old canonical attach path always charged the staged codec and then discarded that result for a matching native CAS entry. First check the same exact digest and size; keep existing physical pricing or compute the same staged cost only if needed. Manifest and graph prices match for every native entry, with no wire or solver change.

| 32 present canonical chunks, 2 MiB | Old median | New median |
|---|---:|---:|
| Compressible, future pack cost | 27.86 ms | 3.68 ms |
| Mixed, future pack cost | 16.99 ms | 3.50 ms |
| Compressible, current-storage cost | 4.09 ms | 3.99 ms |
| Mixed, current-storage cost | 3.63 ms | 3.42 ms |

Resident metadata and source cache warmed in paired tests; no claim for a cold object absent from CAS. Current cost lane largely unchanged as expected. This is native canonical attachment, not whole optimization or remote timing. MA409 composes immediately before it. Use the audit overlay reconstruction, then native/race/static receipts here. Only audit/dot is modified.
