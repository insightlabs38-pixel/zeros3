# MA1249: one-read buffered upload trades memory for less source I/O

**Outcome: retain both experiments and isolate the client.** The same sealed packs as MA1246 ran five crossed triples, with identical one-PUT body, known SHA, signed HEAD and full readback. Timing includes preparation through upload. Stock and ReaderAt read twice; hashing the exact owned buffer and using those same bytes as the signed body read once. Test-only third arm uses the incumbent signed HTTP attempt, not its retry loop.

| Pack | Stock / ReaderAt / one-pass buffered median prepare+PUT | Source passes |
|---|---:|---:|
| 0.92 MB | 5.43 / 4.92 / 4.76 ms | 2 / 2 / 1 |
| 5.25 MB | 26.68 / 23.56 / 22.10 ms | 2 / 2 / 1 |
| 16.65 MB | 78.32 / 62.22 / 64.47 ms | 2 / 2 / 1 |

ReaderAt lowered allocations in 14 of 15 same-order pairs. The one-pass buffer's process allocation ratios ranged around parity or worse rather than retaining ReaderAt's heap benefit. Its completion improved in 13 of 15 pairs but regressions and loopback process variability preclude a throughput claim. The firm difference is halved logical source-read bytes, not necessarily halved physical disk I/O. Client-only measurements and the normal retry/verification lifecycle are separate gates.
