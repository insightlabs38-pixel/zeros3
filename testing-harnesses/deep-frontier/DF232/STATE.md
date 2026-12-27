# DF232 state

- Status: ACTIVE. Contributor slot 1 of group DF232-DF235; DF235 integrates, qualifies and publishes.
- Owner token: df232-21c1859c5280. Lease claimed 2026-12-27T13:13Z, renewed 2026-12-27T14:04:28Z, expires 2026-12-27T15:34:28Z.
- Baseline pin: research/next 7db1c913ced50870e3048604b6803d92802b3aa4 (DF228_COMPLETE DF229_COMPLETE DF230_COMPLETE DF231_COMPLETE
  DF228_DF229_DF230_DF231_INTEGRATED, all leases released; DF231 gates fast PASS 201 s, authority PASS 1020 s on 9f5c2e63).
- Predecessor slot DF228: DF228_READY 974402e7, released, integrated in the pin. No recovery needed.
- Cost map on the pin (DF201 lab rerun, grpc-go 9 releases, local sets): store 8.8 MB, pack sets 2.6 MB, metadata copy 2.9 MB.
  The copy is the open segment (3.3 MB: every small object of a store under 32 MiB), journal 1.3 MB, history 0.6 MB.
  Pack sets have one k/m for the whole store; no root can ask for more (or less) than the store's m.
- Selected (recorded before code), section 16j5 "protection classes":
  1. Per-root commitments in PROTECT.json (format 4, fences older builds): root = usage owner (bucket:NAME, volume:ID,
     tree:ID), class = m parity columns (+ `whole`: locally k <= m, parity alone gives the pack back). A pack's shape is the
     strongest class of the owners its live records serve (the usage scan's attribution, shared closure); default M otherwise.
     Lowered only from a complete scan; migration is the existing encode-new-then-retire. Domain metadata packs take the
     strongest class. `protect class` sets it; `protect commitments [-deep]` is a receipt per root (packs, loose records
     against the newest generation, metadata, verified slices), with its own SHA-256.
  2. Supplementary (DF201 overhead): in a generation beside the store, open segments are covered by parity rows over their
     own immutable 64 KiB pieces instead of a compressed copy (damage, not loss, of that file), journal stays copied.
- Alternatives compared: LRC/LESS-style local groups for domain repair bandwidth (another kernel, no real devices to show
  it); erasure columns across pool members (DF229: a column cannot restore a root alone); store-wide higher m (the
  incumbent: what the classes are measured against).
- Handoff seam: DF233 degraded reads may read per-pack shapes from the classes record; DF235 receipt `ProtectReceipt`.
