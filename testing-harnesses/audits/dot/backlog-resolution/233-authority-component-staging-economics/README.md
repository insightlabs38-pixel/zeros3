# Authority components: loose versus native segment staging

**Held positive implementation direction**, exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d (engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a). This is a storage-stage comparison, not a migration or authority publication patch.

The existing componentSink used by authority import can stage small components in native append segments rather than separate CAS files. Compare unmodified authWritePieces and the existing component sink on authentic version-to-version source delta, native literal envelope over actual compressed ext4 image data, and raw image gzip bytes. Both paths use exactly the same native piece boundaries, SHA and order. Each piece is independently read and checked against the original blob before close and after native reopen. Source delta and literal envelope are decoded independently to exact original bytes. Fresh native stores, four trials per lane shuffled in pairs, no shared warm stores.

| Lane (pieces) | Wall ms loose / segments | Heap allocation bytes | Regular files | Allocated file bytes |
|---|---:|---:|---:|---:|
| Source delta (5) | 5.33 / 7.90 | 50368 / 154128 | 10 / 8 | 73728 / 65536 |
| Literal envelope (257) | 162.72 / 31.12 | 1362540 / 12871696 | 262 / 8 | 8368128 / 8376320 |
| Raw gzip (512) | 340.93 / 74.56 | 2584616 / 21625792 | 517 / 8 | 16789504 / 16814080 |

Large staging wall fell 78–81% and file count by 97–98%. Settled file allocation nearly unchanged (small overhead), allocation traffic 8–9x higher due to segment buffering; small delta is slower. Do not route every migration through componentSink merely because it works for import. Next compare thresholded bounded batches to existing authPieceSink pack/loose policy, actual committed authority records with current GC ownership and exact recovery boundaries; include repeated rewrite/reclamation and cold verification. No new default, no claim of physical space saved for large records and no full authority lifecycle qualification.

Reproduce with exact owner + the two test files and Go1.27, GOMAXPROCS=2. Set ZEROS3_BACKLOG_233_ROOT to the fixture root matching fixture.sha256. Run TestBacklogAuth233ComponentEconomics. Initial test helper erroneously added the header offset twice; corrected helper uses absolute parsed offsets. Both initial and final receipts retained. No production code changed.
