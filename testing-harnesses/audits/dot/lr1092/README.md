# LR1092: sub-leaf component size depends on history shape
Observe all 128 real single-field HTTP spans for each of four LR1086 Vortex releases. Each of the 512 projections equals the independently read local field. Start candidate component grids at those measured leaf positions, preserve every byte including gaps, and account exact SHA-256 body reuse. The model adds the engine's 44-byte pack record header and an assumed 36-byte reference, without actual compression, indexing, allocator, tree, protocol or status costs.

| Two-version estimated bytes | Whole leaf | Best tested alternative |
|---|---:|---:|
| One field edited | 1,695,236 | Whole leaf |
| All fields lightly edited | 3,288,812 | 2,009,924 at 1 KiB |
| 256 rows appended | 3,565,216 | 2,135,776 at 4 KiB |

Current-only costs go the other way (e.g., append current-only is 1,891,860 whole-leaf versus 1,922,580 at 4 KiB). A whole-field read still fetches all selected parts; 1 KiB components increase member fanout. No external parser, format proposal or demonstrated ZeroS3 physical win. First compare actual native CDC in MA4490, then exact concat wire and pack receipts before recommending component hints.
