# LR29 active

Owner: 95dde998af2c38ca424919fb64b4f686
Heartbeat: 2026-12-05T02:20:18Z
Lease until: 2026-12-05T03:05:18Z
Primary pin: closed DF38 7a97e801e273c9a56317590a25b14cfd5549bb70. DF39 current tip observed active, no closure.
Last completed: MA40 exact native range and allocation qualification. See MA40/LR29_HANDOFF.md.
Next: full primary work on native seek/restart, trace actual signed range setup, and test bounded policy alternatives.

Checkpoint: six primary full texts available locally, four directly opened/exported in the cloud browser. Traced normal ranges through repOpenEnvReader, repRangeReader and zsSeek (not repZSReplayFrom). Stock, request-only model setup and bounded-ring variants each passed 414 original-wire reads on Lua, nginx and Zstd release data in modeled, explicit and mixed representations. Sparse, held-out and paired allocation tests are running. Initial prices are in-memory CAS bytes, not physical retained prices.

Measurement checkpoint: all four lanes matched 801 native range receipts each, including both encoder holdouts. Requested-only initialization eliminates 98.1% of allocation for the explicit 4 KiB request in the mixed nginx archive, with modeled controls unchanged. A span-bounded dense ring reduces allocation in all nine early modeled cells (30–57%) but not the two middle/late nginx cells (full reach). Sparse exact heads cut more RAM but are 42–161% slower on the three early nginx cells and are not a general recommendation. Dense 24-bit relative links, real packed-construction price tests, race and signed qualification still pending.

Dense 24-bit links matched all three fixture-set receipts and reduced modeled middle/late 4 KiB allocations by 18.3–18.4%, but cost a repeatable 13.3% time in one cell. Keep only as a conditional alternative. The valid mixed-frame proof adds 144 exact checks per lane. Twenty independently framed zstd controls reproduce the expected storage cost shape; separate indexed-read verification and native ext4/qualifying signed runs are pending.
