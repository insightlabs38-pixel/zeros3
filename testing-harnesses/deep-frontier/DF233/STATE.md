# DF233 state

- Status: active. Contributor slot 2 of group DF232-DF235; DF235 integrates, qualifies and publishes.
- Owner token: df233-fc3fbf4b65c0. Lease claimed 2026-12-27T13:12:17Z, expires 2026-12-27T14:42:17Z (renewed before expiry).
- Baseline pin: research/next 7db1c913ced50870e3048604b6803d92802b3aa4 (DF228_COMPLETE DF229_COMPLETE DF230_COMPLETE DF231_COMPLETE
  DF228_DF229_DF230_DF231_INTEGRATED, all leases released; FF from b6d507fd). Gates (DF231 raw/gate.txt): fast PASS 201 s, authority PASS 1020 s on 9f5c2e63.
- Predecessor slot DF229: COMPLETE, READY 58bfdf4a and released, published at the pin. No recovery needed.
- Mission (adaptive, selected from the cost map below): **selective repair in place** and **metadata repair for stores with a remote**.
  - Cost map (pin, source read): a damaged pack with a set is rebuilt whole: proof read, a second read of every slice, the whole pack staged
    and fsynced, a third read to prove the stage, a rename (16j `protWritePack`, online 16k and offline `protect repair`). One bad 4 KiB
    of a 64 MiB pack costs 64 MiB written and 64 MiB of staging (refused below the free-space floor), and the rename kills every
    cached descriptor. Metadata (16j3) refuses any store with REMOTE.json, sidecars or stubs (errProtMetaRemote, DF201/DF203 limit).
  - Alternatives weighed: (1) slices written in place, proven first as a whole (chosen); (2) repair ordered and skipped by live
    closure (damaged dead records left to GC): small value, GC retires such packs anyway; (3) degraded reads of remote bodies from local
    sets: offloaded packs keep no local columns, a new placement, DF232's domain; (4) read-first range repair before the full one:
    only worth it if (1) leaves the full repair slow; measured after (1).
  - Invariants: only slices that fail their sealed digest are written, and only after the whole pack with them in place proves to be
    its id; states reconstructable (rows decode) -> verified (whole proof) -> durable (written, fsynced, read back to digests). A valid
    slice is never written. Stubs, sidecars, REMOTE.json join the generation; a stub proves itself by header, layout and read index;
    repair reports local damage (mended), remote unavailable (could not ask) and missing (the bucket says it has not the object).
  - Seam: 16j `protWritePack`/`protRepairPack` keep their callers; 16k `healer.fromSet`; 16j3 `mendJudge`, `protMetaClass`,
    `protectCapture`, mendReport. DF232 (protection representation) and DF234 (archives) touch neither; told in README.
