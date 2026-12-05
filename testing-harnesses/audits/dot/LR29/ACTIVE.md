# LR29 active

Owner: 95dde998af2c38ca424919fb64b4f686
Heartbeat: 2026-12-05T02:12:51Z
Lease until: 2026-12-05T02:57:51Z
Primary pin: closed DF38 7a97e801e273c9a56317590a25b14cfd5549bb70. DF39 current tip observed active, no closure.
Last completed: MA40 exact native range and allocation qualification. See MA40/LR29_HANDOFF.md.
Next: full primary work on native seek/restart, trace actual signed range setup, and test bounded policy alternatives.

Checkpoint: six primary full texts available locally, four directly opened/exported in the cloud browser. Traced normal ranges through repOpenEnvReader, repRangeReader and zsSeek (not repZSReplayFrom). Stock, request-only model setup and bounded-ring variants each passed 414 original-wire reads on Lua, nginx and Zstd release data in modeled, explicit and mixed representations. Sparse, held-out and paired allocation tests are running. Initial prices are in-memory CAS bytes, not physical retained prices.
