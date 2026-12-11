# DF69/70 remote uploads: what to port and what to keep experimental

## Qualified, format-preserving
- [MA1257](../MA1257/RESULT.md) reads a <=16 MiB single physical pack
  into the existing owned body buffer once and reuses its proof in the
  same signed request loop. Bundle and multipart paths stay stock.
  This reduces source work, not the size of the buffer. Signed
  offload/recall and both Linux builds passed.
- [MA1258](../MA1258/RESULT.md) avoids nested owner maps for singleton
  cohorts; [MA1248](../MA1248/RESULT.md) adds a sparse metadata guard.
  These alter planning, not upload payload or placement eligibility.
  Use one matching standalone or incremental patch only.

## Experiments, not production requests
- [MA1252](../MA1252/RESULT.md) isolated client allocation on a separate
  authenticated loopback receiver. An approximately 16.65 MB pack
  allocated about 90 KB using direct re-readable ranges, versus 16.79 MB
  buffered. The buffered one-pass control read half as many logical
  source bytes but retained the part-sized allocation.
- [MA1262](../MA1262/RESULT.md) and [MA1263](../MA1263/RESULT.md) add a
  counted 64 KiB handoff slab with separate caller close and source drain.
  Positive signed client allocation was about 156 KB. Test the actual
  transport, retry and stalled-source cleanup before any engine port.
- [MA1243](../MA1243/RESULT.md) replicated earlier first multipart
  dispatch when the destination key is known; completion crossed parity
  on real pack holdouts. Digest-named bundles cannot start before the
  naming digest is known. Do not import a timing claim or change names.

## New evidence: memory, actual reads, and local proof
- [MA1278](../MA1278/RESULT.md) calibrates four synchronized 15 MiB
  bodies: about 60.01 MiB versus 267.75 KiB additional client live heap.
  [MA1275](../MA1275/RESULT.md) shows standard `io.Pipe` with one
  64 KiB slab matches the custom handoff's allocation and passes
  focused caller-close/source-drain lifecycle checks.
- [MA1267](../MA1267/RESULT.md) qualifies normal provider-style retry
  on the older custom handoff. An engine port still needs to price
  per-attempt ownership and all standard transport replay paths.
- [MA1276](../MA1276/RESULT.md) shows why warm source bytes are not
  a storage-device metric. A second resident pass had zero extra
  Linux storage-layer bytes; a second cold pass did not.
- [MA1274](../MA1274/RESULT.md) uses an already-owned buffer for
  the same sidecar bytes; [MA1279](../MA1279/RESULT.md) computes
  the pack-body identifier and whole-object SHA using one state,
  and separately tests bounded raw slices. Keep the remote readback.
- [MA1277](../MA1277/RESULT.md) overlaps the existing sidecar proof
  with network work. 54 exact signed ranges, clear loopback timing
  gain; hold any default until the foreground and worker controls.
- [LR459](../LR459/RESULT.md) explains why ByteTier's memory reuse
  is relevant and provider checksums do not substitute for readback.

## Final sidecar decisions for this baseline
- [MA1281](../MA1281/RESULT.md) is a separately qualified synchronous
  add-on to MA1257. It reduced the late phase and allocated bytes,
  but [MA1286](../MA1286/RESULT.md) found that keeping the snapshot
  until readback retains near its full size. Early proof reduced that
  lifetime; [MA1290](../MA1290/RESULT.md) shows it delays first PUT
  and has no universal completion-time win.
  [MA1293](../MA1293/RESULT.md) preserves a separately qualified
  early alternative. Use it in place of late when readback lifetime
  matters; it does not make buffered PUT itself bounded.
- [MA1287](../MA1287/RESULT.md) and [MA1292](../MA1292/RESULT.md)
  distinguish ordinary residency from forced cache loss. Combined
  snapshot reuse removed nearly the entire second storage-layer read
  only in the forced-loss control; source-pass claims are not device
  or storage-footprint claims.
- Keep unprotected and cooperative overlap out of defaults.
  [MA1282](../MA1282/RESULT.md) gives the one-worker control;
  [MA1283](../MA1283/RESULT.md) and [MA1288](../MA1288/RESULT.md)
  show real signed foreground regressions despite quicker background
  completion.

All results use pinned read-only `08fcb4bc81baa544ca6de6cd497847a66afe47a3`.
The origin was loopback, not an external S3 endpoint. Logical source
bytes and process allocations do not imply physical I/O, peak RSS,
or production throughput.
