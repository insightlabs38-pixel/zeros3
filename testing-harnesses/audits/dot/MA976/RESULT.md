# MA976: roster borrowing accounts for the large remaining SQLite allocation

Both arms in each comparison already have 16 KiB-gated staging. Roster borrowing (1), selected node rows with complete validation (2), and skipping the no-op single prefetch (4) are treated separately. The same two SQLite fixtures passed 3,200 exact native reads and 10 exact whole replays; no signed performance inference.

| Fixture | Lane | Base bytes/request | Roster | Node subset | Skip prefetch | Stack |
|---|---|---:|---:|---:|---:|---:|
| dense-512 | node-crossing | 91,744 | 0.821 | 0.934 | 0.999 | 0.755 |
| dense-512 | one-page | 80,048 | 0.795 | 0.962 | 1.000 | 0.757 |
| dense-512 | spread-4k | 110,586 | 0.852 | 0.990 | 1.000 | 0.842 |
| dense-512 | wide-64k | 750,560 | 0.978 | 1.000 | 1.000 | 0.978 |
| overflow-4096 | node-crossing | 45,840 | 0.978 | 0.868 | 0.999 | 0.844 |
| overflow-4096 | one-page | 26,208 | 0.961 | 0.885 | 0.999 | 0.844 |
| overflow-4096 | spread-4k | 46,680 | 0.978 | 0.933 | 1.000 | 0.911 |
| overflow-4096 | wide-64k | 518,144 | 0.998 | 1.000 | 1.000 | 0.998 |

The dense 29,908-page database now saves 16 KiB per request, or 20.5% for the one-page case, by avoiding the roster copy alone. The 4 KiB-page fixture has a shorter roster and saves only 1 KiB. Node-row subsets can save memory there, but the combined stack slows selected short timings; the prefetch guard saves little. Preserve the isolated small implementation as MA980. No additive throughput claim.
