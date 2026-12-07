# Audit checkpoint
- Owner: bbb4cf9ed8a0f4d4be4418a7; heartbeat 2026-12-07T05:34:27Z; lease until 2026-12-07T06:19:27Z.
- Selected engine MA348 on closed DF48: 1893773d977f5b3d6c954278a04eaf476b27fe6d330dd5a92f8791af34221c70.
- MA348 keeps exact ordered short-reader and parser errors with serial slab CRC, independent of LR188's rejected parallelism.
- LR189 models exact smaller index bytes on native packs, measures bounded Go decode/random lookup, and rejects a universal format change.
- LR190 sampled restart points restore much of random lookup speed for compact checksummed pages; 64-row pages are the bounded first prototype. No engine format.
- MA349 final trade-off and MA350 ordinal tag qualification underway.
